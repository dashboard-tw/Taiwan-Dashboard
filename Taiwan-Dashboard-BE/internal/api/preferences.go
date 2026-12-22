// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"

	"dashboard.tw/backend/internal/db"
)

type pinFolder struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Slugs []string `json:"slugs"`
}

type preferences struct {
	CountyCode    *string     `json:"county_code"`
	HiddenTopics  []string    `json:"hidden_topics"`
	OverviewStyle *string     `json:"overview_style"`
	ShowsPopular  *bool       `json:"shows_popular"`
	PinOrder      []string    `json:"pin_order"`
	PinFolders    []pinFolder `json:"pin_folders"`
	UpdatedAt     time.Time   `json:"updated_at"`
	UpdatedBy     string      `json:"updated_by"`
}

// optional 分得出沒帶、帶 null 和帶值
type optional[T any] struct {
	Set   bool
	Value *T
}

func (o *optional[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if string(b) == "null" {
		o.Value = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	o.Value = &v
	return nil
}

var countyCodeRe = regexp.MustCompile(`^\d{5}$`)

const (
	maxHiddenTopics = 500
	maxPinFolders   = 20
	maxFolderName   = 20
	maxPinned       = 500
)

var overviewStyles = []string{"groups", "folders", "categories"}

func readPreferences(tx *sql.Tx, c *gin.Context, userID int64, lock bool) (*preferences, error) {
	q := `SELECT county_code, hidden_topics, overview_style, shows_popular, pin_order, pin_folders, updated_at, updated_by
		FROM app.user_preferences WHERE user_id = $1`
	if lock {
		q += ` FOR UPDATE`
	}
	var p preferences
	var county sql.NullString
	var folders []byte
	m := pgtype.NewMap()
	err := tx.QueryRowContext(c.Request.Context(), q, userID).Scan(&county, m.SQLScanner(&p.HiddenTopics),
		&p.OverviewStyle, &p.ShowsPopular, m.SQLScanner(&p.PinOrder), &folders, &p.UpdatedAt, &p.UpdatedBy)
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
	if folders != nil {
		if err := json.Unmarshal(folders, &p.PinFolders); err != nil {
			return nil, err
		}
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
		return tx.QueryRowContext(c.Request.Context(), `SELECT EXISTS (SELECT 1 FROM app.session WHERE user_id = $1 AND client <> 'web')`,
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
		CountyCode    *string               `json:"county_code"`
		HiddenTopics  []string              `json:"hidden_topics"`
		OverviewStyle optional[string]      `json:"overview_style"`
		ShowsPopular  optional[bool]        `json:"shows_popular"`
		PinOrder      optional[[]string]    `json:"pin_order"`
		PinFolders    optional[[]pinFolder] `json:"pin_folders"`
		IfUpdatedAt   *time.Time            `json:"if_updated_at"`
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
	if v := in.OverviewStyle.Value; v != nil && !slices.Contains(overviewStyles, *v) {
		writeError(c, http.StatusBadRequest, "invalid_overview_style", "overview_style 只能是 groups、folders 或 categories")
		return
	}
	order, folders, field, msg := cleanPins(in.PinOrder, in.PinFolders)
	if field != "" {
		writeError(c, http.StatusBadRequest, "invalid_"+field, msg)
		return
	}
	if err := h.dropUnknownPins(c, order, folders); err != nil {
		meFail(c, err)
		return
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
		next := preferences{}
		if current != nil {
			next = *current
		}
		if in.OverviewStyle.Set {
			next.OverviewStyle = in.OverviewStyle.Value
		}
		if in.ShowsPopular.Set {
			next.ShowsPopular = in.ShowsPopular.Value
		}
		if in.PinOrder.Set {
			next.PinOrder = *order
		}
		if in.PinFolders.Set {
			next.PinFolders = *folders
		}
		var pinOrder, pinFolders any
		if next.PinOrder != nil {
			pinOrder = next.PinOrder
		}
		if next.PinFolders != nil {
			b, err := json.Marshal(next.PinFolders)
			if err != nil {
				return err
			}
			pinFolders = string(b)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO app.user_preferences (user_id, county_code, hidden_topics, overview_style, shows_popular,
			       pin_order, pin_folders, updated_at, updated_by)
			VALUES ($1, $2, $3::text[], $4, $5, $6::text[], $7::jsonb, clock_timestamp(), $8)
			ON CONFLICT (user_id) DO UPDATE SET county_code = EXCLUDED.county_code, hidden_topics = EXCLUDED.hidden_topics,
			       overview_style = EXCLUDED.overview_style, shows_popular = EXCLUDED.shows_popular,
			       pin_order = EXCLUDED.pin_order, pin_folders = EXCLUDED.pin_folders,
			       updated_at = EXCLUDED.updated_at, updated_by = EXCLUDED.updated_by`,
			u.ID, cc, topics, next.OverviewStyle, next.ShowsPopular, pinOrder, pinFolders, appClientOf(c)); err != nil {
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

// cleanPins 去掉重複，檢查資料夾。回傳的指標是 nil 代表回到預設
func cleanPins(inOrder optional[[]string], inFolders optional[[]pinFolder]) (order *[]string, folders *[]pinFolder, field, msg string) {
	seen := map[string]string{}
	dedupe := func(list []string, where string) ([]string, string) {
		out := []string{}
		for _, s := range list {
			if prev, ok := seen[s]; ok {
				if prev == where {
					continue
				}
				return nil, s
			}
			seen[s] = where
			out = append(out, s)
		}
		return out, ""
	}
	order, folders = new([]string), new([]pinFolder)
	if inOrder.Value != nil {
		*order, _ = dedupe(*inOrder.Value, "order")
	} else {
		*order = nil
	}
	if inFolders.Value == nil {
		*folders = nil
	} else {
		if len(*inFolders.Value) > maxPinFolders {
			return nil, nil, "pin_folders", "資料夾最多 20 個"
		}
		ids := map[string]bool{}
		out := []pinFolder{}
		for _, f := range *inFolders.Value {
			f.ID = strings.TrimSpace(f.ID)
			f.Name = strings.TrimSpace(f.Name)
			switch {
			case f.ID == "" || len(f.ID) > 64:
				return nil, nil, "pin_folders", "資料夾的 id 不正確"
			case ids[f.ID]:
				return nil, nil, "pin_folders", "資料夾的 id 重複了"
			case f.Name == "" || utf8.RuneCountInString(f.Name) > maxFolderName:
				return nil, nil, "pin_folders", "資料夾名稱要 1 到 20 個字"
			}
			ids[f.ID] = true
			slugs, dup := dedupe(f.Slugs, "folder:"+f.ID)
			if dup != "" {
				return nil, nil, "pin_folders", "主題 " + dup + " 重複出現在資料夾或 pin_order"
			}
			f.Slugs = slugs
			out = append(out, f)
		}
		*folders = out
	}
	if len(seen) > maxPinned {
		return nil, nil, "pin_folders", "釘選的主題太多"
	}
	return order, folders, "", ""
}

// dropUnknownPins 略過已經不存在的主題
func (h meHandlers) dropUnknownPins(c *gin.Context, order *[]string, folders *[]pinFolder) error {
	all := []string{}
	if order != nil {
		all = append(all, *order...)
	}
	if folders != nil {
		for _, f := range *folders {
			all = append(all, f.Slugs...)
		}
	}
	if len(all) == 0 {
		return nil
	}
	var known []string
	rows, err := h.db.QueryContext(c.Request.Context(), `SELECT slug FROM app.component WHERE slug = ANY($1::text[])`, all)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return err
		}
		known = append(known, s)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	keep := func(list []string) []string {
		out := []string{}
		for _, s := range list {
			if slices.Contains(known, s) {
				out = append(out, s)
			}
		}
		return out
	}
	if order != nil && *order != nil {
		*order = keep(*order)
	}
	if folders != nil {
		for i := range *folders {
			(*folders)[i].Slugs = keep((*folders)[i].Slugs)
		}
	}
	return nil
}

func writeJSON409(c *gin.Context, current *preferences) {
	c.AbortWithStatusJSON(http.StatusConflict, gin.H{
		"error": gin.H{"code": "conflict", "message": "設定已經在其他裝置改過"},
		"data":  current,
	})
}
