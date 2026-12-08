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
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/db"
	"dashboard.tw/backend/internal/hooks"
)

const (
	feedbackPerDay  = 3
	feedbackPerPage = 20
)

var (
	feedbackKinds    = []string{"want", "issue"}
	feedbackStatuses = []string{"open", "forwarded", "replied", "done", "declined"}
	feedbackSorts    = map[string]string{
		"id_desc":    "f.id DESC",
		"id_asc":     "f.id",
		"votes_desc": "(SELECT count(*) FROM app.feedback_vote v WHERE v.feedback_id = f.id) DESC, f.id DESC",
		"votes_asc":  "(SELECT count(*) FROM app.feedback_vote v WHERE v.feedback_id = f.id), f.id DESC",
		"views_desc": "f.views DESC, f.id DESC",
		"views_asc":  "f.views, f.id DESC",
	}
	feedbackKindName = map[string]string{"want": "想要的資料", "issue": "資料有問題"}
	contactPattern   = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}|09\d{2}[\s-]?\d{3}[\s-]?\d{3}|\(?0\d{1,2}\)?[\s-]?\d{3,4}[\s-]?\d{4}`)
	errFeedbackLimit = errors.New("feedback limit")
	errNoComponent   = errors.New("no component")
	errReplyRequired = errors.New("reply required")
)

type feedbackItem struct {
	ID            int64      `json:"id"`
	Kind          string     `json:"kind"`
	Title         string     `json:"title"`
	Component     string     `json:"component"`
	ComponentName string     `json:"component_name"`
	Author        *string    `json:"author"`
	Status        string     `json:"status"`
	Votes         int        `json:"votes"`
	Views         int        `json:"views"`
	ForwardedTo   []string   `json:"forwarded_to"`
	ForwardedAt   *time.Time `json:"forwarded_at"`
	CreatedAt     time.Time  `json:"created_at"`
	RepliedAt     *time.Time `json:"replied_at"`
}

type feedbackDetail struct {
	feedbackItem
	Body            string          `json:"body"`
	Replies         []feedbackReply `json:"replies"`
	DatasetName     string          `json:"dataset_name"`
	DataFields      string          `json:"data_fields"`
	SuggestedAgency string          `json:"suggested_agency"`
	Identity        string          `json:"identity"`
	Industry        string          `json:"industry"`
}

const feedbackDetailCols = `, f.body, f.dataset_name, f.data_fields, f.suggested_agency, f.identity, f.industry`

func (d *feedbackDetail) dest() []any {
	return []any{&d.Body, &d.DatasetName, &d.DataFields, &d.SuggestedAgency, &d.Identity, &d.Industry}
}

const feedbackSelect = `
	SELECT f.id, f.kind, f.title, f.component, coalesce(c.name, ''), u.display_name, f.anonymous, f.status,
	       (SELECT count(*) FROM app.feedback_vote v WHERE v.feedback_id = f.id), f.views, f.forwarded_to, f.forwarded_at, f.created_at, f.replied_at`

const feedbackFrom = `
	  FROM app.feedback f
	  JOIN app.users u ON u.id = f.user_id
	  LEFT JOIN app.component c ON c.slug = f.component`

func scanFeedback(row interface{ Scan(...any) error }, extra ...any) (feedbackItem, error) {
	var f feedbackItem
	var author string
	var anonymous bool
	m := pgtype.NewMap()
	dest := append([]any{&f.ID, &f.Kind, &f.Title, &f.Component, &f.ComponentName, &author, &anonymous, &f.Status,
		&f.Votes, &f.Views, m.SQLScanner(&f.ForwardedTo), &f.ForwardedAt, &f.CreatedAt, &f.RepliedAt}, extra...)
	if err := row.Scan(dest...); err != nil {
		return f, err
	}
	if !anonymous {
		f.Author = &author
	}
	return f, nil
}

func feedbackParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusNotFound, "not_found", "找不到這則意見")
		return 0, false
	}
	return id, true
}

func likePattern(q string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(q) + "%"
}

func publicFeedback(dbh *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		kind := c.Query("kind")
		if kind != "" && !slices.Contains(feedbackKinds, kind) {
			writeError(c, http.StatusBadRequest, "invalid_kind", "類型只能是 want 或 issue")
			return
		}
		q := strings.TrimSpace(c.Query("q"))
		if utf8.RuneCountInString(q) > 40 {
			writeError(c, http.StatusBadRequest, "invalid_q", "搜尋最多 40 個字")
			return
		}
		page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
		if err != nil || page < 1 || page > 1000 {
			writeError(c, http.StatusBadRequest, "invalid_page", "頁數錯誤")
			return
		}
		status := c.Query("status")
		if status != "" && !slices.Contains(feedbackStatuses, status) {
			writeError(c, http.StatusBadRequest, "invalid_status", "狀態錯誤")
			return
		}
		agency := strings.TrimSpace(c.Query("agency"))
		if utf8.RuneCountInString(agency) > 40 {
			writeError(c, http.StatusBadRequest, "invalid_agency", "機關名稱最多 40 個字")
			return
		}
		order, ok := feedbackSorts[c.DefaultQuery("sort", "id_desc")]
		if !ok {
			writeError(c, http.StatusBadRequest, "invalid_sort", "排序錯誤")
			return
		}
		ctx := c.Request.Context()
		list := []feedbackItem{}
		counts := map[string]int{"want": 0, "issue": 0}
		agencies := []string{}
		var total int
		err = db.AsSystem(ctx, dbh, func(tx *sql.Tx) error {
			where := ` WHERE f.hidden_at IS NULL AND u.status = 'active' AND ($1 = '' OR f.title ILIKE $1 OR f.body ILIKE $1)`
			pattern := ""
			if q != "" {
				pattern = likePattern(q)
			}
			rows, err := tx.QueryContext(ctx, `SELECT f.kind, count(*)`+feedbackFrom+where+` GROUP BY 1`, pattern)
			if err != nil {
				return err
			}
			for rows.Next() {
				var k string
				var n int
				if err := rows.Scan(&k, &n); err != nil {
					rows.Close()
					return err
				}
				counts[k] = n
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
			m := pgtype.NewMap()
			if err := tx.QueryRowContext(ctx, `SELECT coalesce(array_agg(DISTINCT a ORDER BY a), '{}')`+feedbackFrom+`, unnest(f.forwarded_to) a
				 WHERE f.hidden_at IS NULL AND u.status = 'active' AND ($1 = '' OR f.kind = $1)`, kind).Scan(m.SQLScanner(&agencies)); err != nil {
				return err
			}
			filter := where + ` AND ($2 = '' OR f.kind = $2) AND ($3 = '' OR f.status = $3) AND ($4 = '' OR $4 = ANY (f.forwarded_to))`
			if err := tx.QueryRowContext(ctx, `SELECT count(*)`+feedbackFrom+filter, pattern, kind, status, agency).Scan(&total); err != nil {
				return err
			}
			rows, err = tx.QueryContext(ctx, feedbackSelect+feedbackFrom+filter+`
				 ORDER BY `+order+` LIMIT $5 OFFSET $6`, pattern, kind, status, agency, feedbackPerPage, (page-1)*feedbackPerPage)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				f, err := scanFeedback(rows)
				if err != nil {
					return err
				}
				list = append(list, f)
			}
			return rows.Err()
		})
		if err != nil {
			adminFail(c, err)
			return
		}
		c.Header("Cache-Control", "public, max-age=30")
		writeData(c, http.StatusOK, list, gin.H{"total": total, "counts": counts, "agencies": agencies, "page": page, "per_page": feedbackPerPage})
	}
}

func publicFeedbackDetail(dbh *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := feedbackParam(c)
		if !ok {
			return
		}
		ctx := c.Request.Context()
		var d feedbackDetail
		err := db.AsSystem(ctx, dbh, func(tx *sql.Tx) error {
			var err error
			d.feedbackItem, err = scanFeedback(tx.QueryRowContext(ctx, feedbackSelect+feedbackDetailCols+feedbackFrom+`
				 WHERE f.id = $1 AND f.hidden_at IS NULL AND u.status = 'active'`, id), d.dest()...)
			if err != nil {
				return err
			}
			d.Replies, err = loadReplies(ctx, tx, id, false)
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
		c.Header("Cache-Control", "public, max-age=30")
		writeData(c, http.StatusOK, d, nil)
	}
}

func recordFeedbackView(dbh *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := feedbackParam(c)
		if !ok {
			return
		}
		ctx := c.Request.Context()
		err := db.AsSystem(ctx, dbh, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `UPDATE app.feedback SET views = views + 1 WHERE id = $1 AND hidden_at IS NULL`, id)
			return err
		})
		if err != nil {
			adminFail(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

type feedbackInput struct {
	Kind            string `json:"kind"`
	Title           string `json:"title"`
	Body            string `json:"body"`
	Component       string `json:"component"`
	Anonymous       bool   `json:"anonymous"`
	DatasetName     string `json:"dataset_name"`
	DataFields      string `json:"data_fields"`
	SuggestedAgency string `json:"suggested_agency"`
	Identity        string `json:"identity"`
	Industry        string `json:"industry"`
}

func (in *feedbackInput) validate(c *gin.Context) bool {
	fail := func(code, msg string) bool {
		writeError(c, http.StatusBadRequest, code, msg)
		return false
	}
	var ok bool
	if !slices.Contains(feedbackKinds, in.Kind) {
		return fail("invalid_kind", "請選擇類型")
	}
	if in.Title, ok = visibleText(in.Title, 60, false); !ok {
		return fail("invalid_title", "標題要 1 到 60 個字")
	}
	if in.Body, ok = visibleText(in.Body, 1000, true); !ok {
		if in.Kind == "want" {
			return fail("invalid_body", "建議原因要 1 到 1000 個字")
		}
		return fail("invalid_body", "說明要 1 到 1000 個字")
	}
	in.Component = strings.TrimSpace(in.Component)
	if in.Kind == "issue" && in.Component == "" {
		return fail("component_required", "請選擇相關圖表")
	}
	if in.Component != "" && !slugPattern.MatchString(in.Component) {
		return fail("invalid_component", "找不到這張圖表")
	}
	if in.Kind == "want" {
		in.DatasetName = ""
		in.DataFields = strings.TrimSpace(in.DataFields)
		if in.DataFields != "" {
			if in.DataFields, ok = visibleText(in.DataFields, 500, true); !ok {
				return fail("invalid_data_fields", "建議開放的欄位最多 500 個字")
			}
		}
		if in.SuggestedAgency != "" && !slices.Contains(feedbackAgencies, in.SuggestedAgency) {
			return fail("invalid_agency", "請從清單選擇機關")
		}
		if !slices.Contains(feedbackIdentities, in.Identity) {
			return fail("invalid_identity", "請選擇身分別")
		}
		if !slices.Contains(feedbackIndustries, in.Industry) {
			return fail("invalid_industry", "請選擇產業領域")
		}
	} else {
		in.DatasetName, in.DataFields, in.SuggestedAgency, in.Identity, in.Industry = "", "", "", "", ""
	}
	if contactPattern.MatchString(strings.Join([]string{in.Title, in.Body, in.DatasetName, in.DataFields}, "\n")) {
		return fail("contact_info", "內容不能有 Email 或電話號碼")
	}
	return true
}

var slugPattern = regexp.MustCompile(`^[a-z0-9-]{1,80}$`)

func (h meHandlers) createFeedback(c *gin.Context) {
	var in feedbackInput
	if !bindJSON(c, &in) || !in.validate(c) {
		return
	}
	u := h.user(c)
	var id int64
	ok, err := h.submit.run(c, func(ctx context.Context) error {
		if in.Component != "" {
			var exists bool
			if err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
				return tx.QueryRowContext(ctx,
					`SELECT EXISTS (SELECT 1 FROM app.component WHERE slug = $1 AND status = 'published')`, in.Component).Scan(&exists)
			}); err != nil {
				return err
			}
			if !exists {
				return errNoComponent
			}
		}
		return h.asUser(c, func(tx *sql.Tx) error {
			var recent int
			if err := tx.QueryRowContext(ctx, `
				SELECT count(*) FROM app.feedback WHERE user_id = $1 AND created_at > now() - interval '1 day'`, u.ID).Scan(&recent); err != nil {
				return err
			}
			if recent >= feedbackPerDay {
				return errFeedbackLimit
			}
			if err := tx.QueryRowContext(ctx, `
				INSERT INTO app.feedback (kind, user_id, title, body, component, anonymous,
				                          dataset_name, data_fields, suggested_agency, identity, industry)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id`,
				in.Kind, u.ID, in.Title, in.Body, in.Component, in.Anonymous,
				in.DatasetName, in.DataFields, in.SuggestedAgency, in.Identity, in.Industry).Scan(&id); err != nil {
				return err
			}
			return auth.AuditTx(ctx, tx, &u.ID, "feedback.submit", fmt.Sprintf("feedback:%d", id), nil, c.ClientIP())
		})
	})
	if !ok {
		return
	}
	switch {
	case errors.Is(err, errFeedbackLimit):
		writeError(c, http.StatusTooManyRequests, "daily_limit", fmt.Sprintf("每天最多送出 %d 則意見，明天再來", feedbackPerDay))
		return
	case errors.Is(err, errNoComponent):
		writeError(c, http.StatusBadRequest, "invalid_component", "找不到這張圖表")
		return
	case err != nil:
		meFail(c, err)
		return
	}
	site := siteOf(h.auth.Origins)
	author := u.DisplayName
	if in.Anonymous {
		author += "（匿名）"
	}
	h.auth.Hooks.Emit(c.Request.Context(), hooks.EventFeedback, hooks.Message{
		Title: feedbackKindName[in.Kind] + "：" + in.Title, Level: hooks.LevelInfo, URL: fmt.Sprintf("%s/feedback/%d", site, id),
		Text: in.Body, Fields: []hooks.Field{{Name: "提出者", Value: author}},
	})
	writeData(c, http.StatusCreated, gin.H{"id": id}, nil)
}

func (h meHandlers) feedbackVotes(c *gin.Context) {
	ids := []int64{}
	err := h.asUser(c, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(c.Request.Context(), `SELECT feedback_id FROM app.feedback_vote WHERE user_id = $1`, h.user(c).ID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return rows.Err()
	})
	if err != nil {
		meFail(c, err)
		return
	}
	writeData(c, http.StatusOK, ids, nil)
}

func (h meHandlers) voteFeedback(c *gin.Context) {
	id, ok := feedbackParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	add := c.Request.Method == http.MethodPut
	var votes int
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		var visible bool
		if err := tx.QueryRowContext(ctx, `SELECT hidden_at IS NULL FROM app.feedback WHERE id = $1`, id).Scan(&visible); err != nil {
			return err
		}
		if !visible {
			return sql.ErrNoRows
		}
		uid := h.user(c).ID
		var err error
		if add {
			_, err = tx.ExecContext(ctx, `INSERT INTO app.feedback_vote (feedback_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, uid)
		} else {
			_, err = tx.ExecContext(ctx, `DELETE FROM app.feedback_vote WHERE feedback_id = $1 AND user_id = $2`, id, uid)
		}
		if err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, `SELECT count(*) FROM app.feedback_vote WHERE feedback_id = $1`, id).Scan(&votes)
	})
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "找不到這則意見")
		return
	}
	if err != nil {
		meFail(c, err)
		return
	}
	writeData(c, http.StatusOK, gin.H{"votes": votes, "voted": add}, nil)
}

type adminFeedback struct {
	feedbackDetail
	UserID     int64      `json:"user_id"`
	UserName   string     `json:"user_name"`
	Anonymous  bool       `json:"anonymous"`
	HiddenAt   *time.Time `json:"hidden_at"`
	HiddenNote string     `json:"hidden_note"`
	Agencies   []string   `json:"agencies"`
}

func (h adminHandlers) feedbackList(c *gin.Context) {
	if _, ok := mustAdmin(c); !ok {
		return
	}
	ctx := c.Request.Context()
	list := []adminFeedback{}
	m := pgtype.NewMap()
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, adminFeedbackSelect+`
			 ORDER BY (f.status = 'open' AND f.hidden_at IS NULL) DESC, f.id DESC LIMIT 200`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			a, err := scanAdminFeedback(rows, m)
			if err != nil {
				return err
			}
			list = append(list, a)
		}
		return rows.Err()
	})
	if err != nil {
		adminFail(c, err)
		return
	}
	writeData(c, http.StatusOK, list, nil)
}

func (h adminHandlers) updateFeedback(c *gin.Context) {
	me, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := feedbackParam(c)
	if !ok {
		return
	}
	var in struct {
		Status      string   `json:"status"`
		ForwardedTo []string `json:"forwarded_to"`
		Hidden      bool     `json:"hidden"`
		HiddenNote  string   `json:"hidden_note"`
		DatasetName string   `json:"dataset_name"`
		DataFields  string   `json:"data_fields"`
	}
	if !bindJSON(c, &in) {
		return
	}
	in.HiddenNote = strings.TrimSpace(in.HiddenNote)
	in.DatasetName = strings.TrimSpace(in.DatasetName)
	in.DataFields = strings.TrimSpace(in.DataFields)
	agencies := []string{}
	for _, a := range in.ForwardedTo {
		a, ok := visibleText(a, 40, false)
		if !ok {
			writeError(c, http.StatusBadRequest, "invalid_agency", "機關名稱要 1 到 40 個字")
			return
		}
		if !slices.Contains(agencies, a) {
			agencies = append(agencies, a)
		}
	}
	switch {
	case len(agencies) > 10:
		writeError(c, http.StatusBadRequest, "invalid_agency", "最多轉交 10 個機關")
		return
	case in.Status == "forwarded" && len(agencies) == 0:
		writeError(c, http.StatusBadRequest, "agency_required", "請填寫轉交的機關")
		return
	case !slices.Contains(feedbackStatuses, in.Status):
		writeError(c, http.StatusBadRequest, "invalid_status", "請選擇狀態")
		return
	case utf8.RuneCountInString(in.DatasetName) > 100:
		writeError(c, http.StatusBadRequest, "invalid_dataset_name", "資料集名稱最多 100 個字")
		return
	case utf8.RuneCountInString(in.DataFields) > 500:
		writeError(c, http.StatusBadRequest, "invalid_data_fields", "開放欄位最多 500 個字")
		return
	case utf8.RuneCountInString(in.HiddenNote) > 200:
		writeError(c, http.StatusBadRequest, "invalid_note", "隱藏原因最多 200 個字")
		return
	}
	ctx := c.Request.Context()
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		var replies int
		if err := tx.QueryRowContext(ctx, `
			SELECT (SELECT count(*) FROM app.feedback_reply r WHERE r.feedback_id = f.id AND r.hidden_at IS NULL)
			  FROM app.feedback f WHERE f.id = $1 FOR UPDATE`, id).Scan(&replies); err != nil {
			return err
		}
		if in.Status != "open" && in.Status != "forwarded" && replies == 0 {
			return errReplyRequired
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE app.feedback
			   SET status = $2, forwarded_to = $5,
			       forwarded_at = CASE WHEN cardinality($5::text[]) = 0 THEN NULL ELSE coalesce(forwarded_at, now()) END,
			       hidden_at = CASE WHEN $3 THEN coalesce(hidden_at, now()) END, hidden_note = $4,
			       dataset_name = $6, data_fields = $7, updated_at = now()
			 WHERE id = $1`, id, in.Status, in.Hidden, in.HiddenNote, agencies, in.DatasetName, in.DataFields); err != nil {
			return err
		}
		return auth.AuditTx(ctx, tx, &me.ID, "admin.feedback.update", fmt.Sprintf("feedback:%d", id),
			map[string]any{"status": in.Status, "hidden": in.Hidden}, c.ClientIP())
	})
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeError(c, http.StatusNotFound, "not_found", "找不到這則意見")
	case errors.Is(err, errReplyRequired):
		writeError(c, http.StatusBadRequest, "reply_required", "請先回覆")
	case err != nil:
		adminFail(c, err)
	default:
		c.Status(http.StatusNoContent)
	}
}
