// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/db"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

const defaultReplySignature = "臺灣儀表板"

type feedbackReply struct {
	ID        int64      `json:"id"`
	Signature string     `json:"signature"`
	Body      string     `json:"body"`
	CreatedAt time.Time  `json:"created_at"`
	EditedAt  *time.Time `json:"edited_at"`
	Hidden    bool       `json:"hidden,omitempty"`
}

func loadReplies(ctx context.Context, tx *sql.Tx, id int64, withHidden bool) ([]feedbackReply, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, signature, body, created_at, edited_at, hidden_at IS NOT NULL
		  FROM app.feedback_reply
		 WHERE feedback_id = $1 AND ($2 OR hidden_at IS NULL)
		 ORDER BY id`, id, withHidden)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []feedbackReply{}
	for rows.Next() {
		var r feedbackReply
		if err := rows.Scan(&r.ID, &r.Signature, &r.Body, &r.CreatedAt, &r.EditedAt, &r.Hidden); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

const adminFeedbackSelect = feedbackSelect + feedbackDetailCols + `, f.user_id, u.display_name, f.anonymous, f.hidden_at, f.hidden_note,
	       coalesce((SELECT array_agg(DISTINCT d.source_agency ORDER BY d.source_agency) FROM app.dataset d WHERE d.id = ANY (c.dataset_ids)), '{}')` + feedbackFrom

func scanAdminFeedback(row interface{ Scan(...any) error }, m *pgtype.Map) (adminFeedback, error) {
	var a adminFeedback
	var err error
	a.feedbackItem, err = scanFeedback(row, append(a.dest(), &a.UserID, &a.UserName, &a.Anonymous, &a.HiddenAt, &a.HiddenNote, m.SQLScanner(&a.Agencies))...)
	return a, err
}

func (h adminHandlers) feedbackDetail(c *gin.Context) {
	if _, ok := mustAdmin(c); !ok {
		return
	}
	id, ok := feedbackParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var a adminFeedback
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		var err error
		a, err = scanAdminFeedback(tx.QueryRowContext(ctx, adminFeedbackSelect+` WHERE f.id = $1`, id), pgtype.NewMap())
		if err != nil {
			return err
		}
		a.Replies, err = loadReplies(ctx, tx, id, true)
		return err
	})
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "找不到這則意見")
		return
	}
	if err != nil {
		adminFail(c, err)
		return
	}
	writeData(c, http.StatusOK, a, nil)
}

func replyBody(c *gin.Context, s string) (string, bool) {
	s, ok := visibleText(s, 1000, true)
	if !ok {
		writeError(c, http.StatusBadRequest, "invalid_reply", "回覆要 1 到 1000 個字")
	}
	return s, ok
}

func (h adminHandlers) createFeedbackReply(c *gin.Context) {
	me, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := feedbackParam(c)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if !bindJSON(c, &in) {
		return
	}
	body, ok := replyBody(c, in.Body)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var owner, replyID int64
	var title string
	var hidden bool
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `SELECT user_id, title, hidden_at IS NOT NULL FROM app.feedback WHERE id = $1 FOR UPDATE`, id).
			Scan(&owner, &title, &hidden); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO app.feedback_reply (feedback_id, author_id, signature, body)
			SELECT $1, u.id, coalesce(nullif(u.reply_signature, ''), $4), $3 FROM app.users u WHERE u.id = $2
			RETURNING id`, id, me.ID, body, defaultReplySignature).Scan(&replyID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE app.feedback
			   SET replied_at = now(), updated_at = now(),
			       status = CASE WHEN status = 'open' THEN 'replied' ELSE status END
			 WHERE id = $1`, id); err != nil {
			return err
		}
		return auth.AuditTx(ctx, tx, &me.ID, "admin.feedback.reply", fmt.Sprintf("feedback:%d", id),
			map[string]any{"reply": replyID}, c.ClientIP())
	})
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "找不到這則意見")
		return
	}
	if err != nil {
		adminFail(c, err)
		return
	}
	if !hidden {
		h.notify.FeedbackReplied(owner, title, body, fmt.Sprintf("%s/feedback/%d", h.site, id))
	}
	writeData(c, http.StatusCreated, gin.H{"id": replyID}, nil)
}

func (h adminHandlers) updateFeedbackReply(c *gin.Context) {
	me, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := feedbackParam(c)
	if !ok {
		return
	}
	replyID, err := strconv.ParseInt(c.Param("reply"), 10, 64)
	if err != nil || replyID <= 0 {
		writeError(c, http.StatusNotFound, "not_found", "找不到這則回覆")
		return
	}
	var in struct {
		Body   *string `json:"body"`
		Hidden *bool   `json:"hidden"`
	}
	if !bindJSON(c, &in) {
		return
	}
	if in.Body == nil && in.Hidden == nil {
		writeError(c, http.StatusBadRequest, "nothing_to_update", "沒有要修改的內容")
		return
	}
	body := ""
	if in.Body != nil {
		if body, ok = replyBody(c, *in.Body); !ok {
			return
		}
	}
	ctx := c.Request.Context()
	err = db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE app.feedback_reply
			   SET body = CASE WHEN $3 THEN $4 ELSE body END,
			       edited_at = CASE WHEN $3 AND body <> $4 THEN now() ELSE edited_at END,
			       hidden_at = CASE WHEN $5::boolean IS NULL THEN hidden_at WHEN $5 THEN coalesce(hidden_at, now()) END
			 WHERE id = $2 AND feedback_id = $1`, id, replyID, in.Body != nil, body, in.Hidden)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE app.feedback
			   SET replied_at = (SELECT max(created_at) FROM app.feedback_reply WHERE feedback_id = $1 AND hidden_at IS NULL),
			       updated_at = now()
			 WHERE id = $1`, id); err != nil {
			return err
		}
		return auth.AuditTx(ctx, tx, &me.ID, "admin.feedback.reply.update", fmt.Sprintf("feedback:%d", id),
			map[string]any{"reply": replyID, "edited": in.Body != nil, "hidden": in.Hidden}, c.ClientIP())
	})
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "找不到這則回覆")
		return
	}
	if err != nil {
		adminFail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h adminHandlers) replySignature(c *gin.Context) {
	me, ok := mustAdmin(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var sig string
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `SELECT reply_signature FROM app.users WHERE id = $1`, me.ID).Scan(&sig)
	})
	if err != nil {
		adminFail(c, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"signature": sig, "default": defaultReplySignature}, nil)
}

func (h adminHandlers) setReplySignature(c *gin.Context) {
	me, ok := mustAdmin(c)
	if !ok {
		return
	}
	var in struct {
		Signature string `json:"signature"`
	}
	if !bindJSON(c, &in) {
		return
	}
	sig := strings.TrimSpace(in.Signature)
	if sig != "" {
		var ok bool
		if sig, ok = visibleText(sig, 30, false); !ok {
			writeError(c, http.StatusBadRequest, "invalid_signature", "署名最多 30 個字")
			return
		}
	}
	ctx := c.Request.Context()
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE app.users SET reply_signature = $2 WHERE id = $1`, me.ID, sig); err != nil {
			return err
		}
		return auth.AuditTx(ctx, tx, &me.ID, "admin.reply_signature", fmt.Sprintf("user:%d", me.ID),
			map[string]any{"signature": sig}, c.ClientIP())
	})
	if err != nil {
		adminFail(c, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"signature": sig, "default": defaultReplySignature}, nil)
}
