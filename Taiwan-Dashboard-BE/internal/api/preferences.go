// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"dashboard.tw/backend/internal/db"
)

type preferences struct {
	CountyCode   *string   `json:"county_code"`
	HiddenTopics []string  `json:"hidden_topics"`
	UpdatedAt    time.Time `json:"updated_at"`
	UpdatedBy    string    `json:"updated_by"`
}

var countyCodeRe = regexp.MustCompile(`^\d{5}$`)

const maxHiddenTopics = 500

func readPreferences(tx *sql.Tx, c *gin.Context, userID int64, lock bool) (*preferences, error) {
	q := `SELECT county_code, hidden_topics, updated_at, updated_by FROM app.user_preferences WHERE user_id = $1`
	if lock {
		q += ` FOR UPDATE`
	}
	var p preferences
	var county sql.NullString
	err := tx.QueryRowContext(c.Request.Context(), q, userID).Scan(&county, pgtype.NewMap().SQLScanner(&p.HiddenTopics), &p.UpdatedAt, &p.UpdatedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if county.Valid {
		p.CountyCode = &county.String
	}
	if p.HiddenTopics == nil {
		p.HiddenTopics = []string{}
	}
	return &p, nil
}

func (h meHandlers) getPreferences(c *gin.Context) {
	var p *preferences
	var linked bool
	err := h.asUser(c, func(tx *sql.Tx) (err error) {
		if p, err = readPreferences(tx, c, h.user(c).ID, false); err != nil {
			return err
		}
		return tx.QueryRowContext(c, `SELECT EXISTS (SELECT 1 FROM app.session WHERE user_id = $1 AND client <> 'web')`,
			h.user(c).ID).Scan(&linked)
	})
	if err != nil {
		meFail(c, err)
		return
	}
	writeData(c, http.StatusOK, p, gin.H{"app_linked": linked, "app_store": h.auth.AppStore, "play_store": h.auth.PlayStore})
}

var errPrefConflict = errors.New("preferences changed")

func (h meHandlers) putPreferences(c *gin.Context) {
	var in struct {
		CountyCode   *string    `json:"county_code"`
		HiddenTopics []string   `json:"hidden_topics"`
		IfUpdatedAt  *time.Time `json:"if_updated_at"`
	}
	if !bindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	county := ""
	if in.CountyCode != nil {
		county = *in.CountyCode
	}
	if county != "" {
		ok := countyCodeRe.MatchString(county)
		if ok {
			err := h.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM ref.county WHERE code = $1)`, county).Scan(&ok)
			if err != nil {
				meFail(c, err)
				return
			}
		}
		if !ok {
			writeError(c, http.StatusBadRequest, "invalid_county_code", "縣市代碼不存在")
			return
		}
	}
	topics := []string{}
	for _, s := range in.HiddenTopics {
		if !slices.Contains(topics, s) {
			topics = append(topics, s)
		}
	}
	if len(topics) > maxHiddenTopics {
		writeError(c, http.StatusBadRequest, "invalid_hidden_topics", "隱藏的主題太多")
		return
	}
	if len(topics) > 0 {
		var known int
		if err := h.db.QueryRowContext(ctx, `SELECT count(*) FROM app.component WHERE slug = ANY($1::text[])`, topics).Scan(&known); err != nil {
			meFail(c, err)
			return
		}
		if known != len(topics) {
			writeError(c, http.StatusBadRequest, "invalid_hidden_topics", "有不存在的主題")
			return
		}
	}
	u := h.user(c)
	var current, saved *preferences
	countyChanged := false
	err := h.asUser(c, func(tx *sql.Tx) error {
		var err error
		if current, err = readPreferences(tx, c, u.ID, true); err != nil {
			return err
		}
		switch {
		case current == nil && in.IfUpdatedAt != nil,
			current != nil && (in.IfUpdatedAt == nil || !current.UpdatedAt.Equal(in.IfUpdatedAt.Truncate(time.Microsecond))):
			return errPrefConflict
		}
		old := ""
		if current != nil && current.CountyCode != nil {
			old = *current.CountyCode
		}
		countyChanged = old != county
		var cc any
		if county != "" {
			cc = county
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO app.user_preferences (user_id, county_code, hidden_topics, updated_at, updated_by)
			VALUES ($1, $2, $3::text[], clock_timestamp(), $4)
			ON CONFLICT (user_id) DO UPDATE SET county_code = EXCLUDED.county_code, hidden_topics = EXCLUDED.hidden_topics,
			       updated_at = EXCLUDED.updated_at, updated_by = EXCLUDED.updated_by`,
			u.ID, cc, topics, appClientOf(c)); err != nil {
			return err
		}
		saved, err = readPreferences(tx, c, u.ID, false)
		return err
	})
	if errors.Is(err, errPrefConflict) {
		writeJSON409(c, current)
		return
	}
	if err != nil {
		meFail(c, err)
		return
	}
	if countyChanged {
		var cc any
		if county != "" {
			cc = county
		}
		err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `UPDATE app.push_device SET county_code = $2 WHERE user_id = $1`, u.ID, cc)
			return err
		})
		if err != nil {
			meFail(c, err)
			return
		}
	}
	writeData(c, http.StatusOK, saved, nil)
}

func writeJSON409(c *gin.Context, current *preferences) {
	c.AbortWithStatusJSON(http.StatusConflict, gin.H{
		"error": gin.H{"code": "conflict", "message": "設定已經在其他裝置改過"},
		"data":  current,
	})
}
