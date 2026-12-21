// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/screen"
)

const templateColumns = `id, key, name, description, component_slug, dataset_id, trigger, scope,
	coalesce(direction, ''), threshold, threshold_min, threshold_max, custom_threshold,
	cooldown_minutes, title_template, body_template, enabled,
	coalesce((SELECT c.status = 'published' FROM app.component c WHERE c.slug = component_slug), trigger = 'weather_change')`

func queryTemplates(ctx context.Context, tx *sql.Tx, where string, args ...any) ([]Template, error) {
	rows, err := tx.QueryContext(ctx, `SELECT `+templateColumns+` FROM app.push_template `+where+` ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Template{}
	for rows.Next() {
		var t Template
		if err := rows.Scan(&t.ID, &t.Key, &t.Name, &t.Description, &t.Component, &t.Dataset, &t.Trigger, &t.Scope,
			&t.Direction, &t.Threshold, &t.ThresholdMin, &t.ThresholdMax, &t.CustomThreshold,
			&t.CooldownMinutes, &t.Title, &t.Body, &t.Enabled, &t.ComponentActive); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

var ErrDuplicateKey = errors.New("這個代碼已經有人用了")

func nullDir(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (e *Engine) Templates(ctx context.Context) ([]Template, error) {
	var out []Template
	err := e.sys(ctx, func(tx *sql.Tx) error {
		var err error
		out, err = queryTemplates(ctx, tx, "")
		return err
	})
	return out, err
}

// SaveTemplate creates a template when ID is 0, otherwise updates it.
func (e *Engine) SaveTemplate(ctx context.Context, t *Template) error {
	err := e.sys(ctx, func(tx *sql.Tx) error {
		status := "published"
		var err error
		if t.Trigger != TriggerWeather {
			err = tx.QueryRowContext(ctx, `SELECT status FROM app.component WHERE slug = $1`, t.Component).Scan(&status)
		}
		if errors.Is(err, sql.ErrNoRows) {
			return fieldErr("component_slug", "找不到這個元件")
		}
		if err != nil {
			return err
		}
		t.ComponentActive = status == "published"
		args := []any{t.Key, t.Name, t.Description, t.Component, t.Dataset, t.Trigger, t.Scope, nullDir(t.Direction),
			t.Threshold, t.ThresholdMin, t.ThresholdMax, t.CustomThreshold, t.CooldownMinutes, t.Title, t.Body, t.Enabled}
		if t.ID == 0 {
			return tx.QueryRowContext(ctx, `
				INSERT INTO app.push_template (key, name, description, component_slug, dataset_id, trigger, scope, direction,
				       threshold, threshold_min, threshold_max, custom_threshold, cooldown_minutes, title_template, body_template, enabled)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16) RETURNING id`, args...).Scan(&t.ID)
		}
		var old struct{ component, dataset, trigger, scope string }
		err = tx.QueryRowContext(ctx, `SELECT component_slug, dataset_id, trigger, scope FROM app.push_template WHERE id = $1 FOR UPDATE`, t.ID).
			Scan(&old.component, &old.dataset, &old.trigger, &old.scope)
		if err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `
			UPDATE app.push_template SET key=$1, name=$2, description=$3, component_slug=$4, dataset_id=$5, trigger=$6, scope=$7,
			       direction=$8, threshold=$9, threshold_min=$10, threshold_max=$11, custom_threshold=$12, cooldown_minutes=$13,
			       title_template=$14, body_template=$15, enabled=$16, updated_at=now()
			 WHERE id = $17`, append(args, t.ID)...)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
		if old.component != t.Component || old.dataset != t.Dataset || old.trigger != t.Trigger || old.scope != t.Scope {
			if _, err := tx.ExecContext(ctx, `DELETE FROM app.push_snapshot WHERE template_id = $1`, t.ID); err != nil {
				return err
			}
		}
		if t.CustomThreshold {
			_, err = tx.ExecContext(ctx, `UPDATE app.push_subscription SET threshold = NULL
				WHERE template_id = $1 AND threshold IS NOT NULL AND (threshold < $2 OR threshold > $3)`, t.ID, *t.ThresholdMin, *t.ThresholdMax)
		} else {
			_, err = tx.ExecContext(ctx, `UPDATE app.push_subscription SET threshold = NULL WHERE template_id = $1`, t.ID)
		}
		return err
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return ErrDuplicateKey
	}
	return err
}

// CatalogEntry is what the app shows in its settings.
type CatalogEntry struct {
	Key             string   `json:"key"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Component       string   `json:"component"`
	Scope           string   `json:"scope"`
	CustomThreshold bool     `json:"custom_threshold"`
	Direction       string   `json:"direction,omitempty"`
	Threshold       *float64 `json:"threshold,omitempty"`
	ThresholdMin    *float64 `json:"threshold_min,omitempty"`
	ThresholdMax    *float64 `json:"threshold_max,omitempty"`
	Unit            string   `json:"unit"`
}

func (e *Engine) Catalog(ctx context.Context, unit func(slug string) string) ([]CatalogEntry, error) {
	var list []Template
	err := e.sys(ctx, func(tx *sql.Tx) error {
		var err error
		list, err = queryTemplates(ctx, tx, `WHERE enabled`)
		return err
	})
	if err != nil {
		return nil, err
	}
	out := make([]CatalogEntry, 0, len(list))
	for _, t := range list {
		c := CatalogEntry{Key: t.Key, Name: t.Name, Description: t.Description, Component: t.Component, Scope: t.Scope,
			CustomThreshold: t.CustomThreshold, Direction: t.Direction, Threshold: t.Threshold,
			ThresholdMin: t.ThresholdMin, ThresholdMax: t.ThresholdMax}
		if unit != nil {
			c.Unit = unit(t.Component)
		}
		out = append(out, c)
	}
	return out, nil
}

type Device struct {
	ID         string `json:"id"`
	Platform   string `json:"platform"`
	Token      string `json:"token"`
	Sandbox    bool   `json:"sandbox"`
	AppVersion string `json:"app_version"`
	Locale     string `json:"locale"`
	County     string `json:"county"`
	Sound      string `json:"sound"`
	UserID     int64  `json:"-"`
}

var (
	uuidRe    = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	tokenRe   = regexp.MustCompile(`^[A-Za-z0-9_:.\-]+$`)
	versionRe = regexp.MustCompile(`^[0-9A-Za-z.\-+ ()]{0,40}$`)
	localeRe  = regexp.MustCompile(`^[A-Za-z]{0,8}([-_][A-Za-z0-9]{1,8}){0,2}$`)
	countyRe  = regexp.MustCompile(`^\d{5}$`)
	soundRe   = regexp.MustCompile(`^dtw-[a-z0-9-]{1,40}\.wav$`)
)

func ValidDeviceID(id string) bool { return uuidRe.MatchString(strings.ToLower(id)) }

func (d *Device) Validate() error {
	d.ID = strings.ToLower(d.ID)
	switch {
	case !uuidRe.MatchString(d.ID):
		return fieldErr("id", "裝置代碼要是 UUID")
	case d.Platform != "ios" && d.Platform != "android":
		return fieldErr("platform", "平台要是 ios 或 android")
	case len(d.Token) < 8 || len(d.Token) > 4096 || !tokenRe.MatchString(d.Token):
		return fieldErr("token", "推播 token 格式不對")
	case !versionRe.MatchString(d.AppVersion):
		return fieldErr("app_version", "版本格式不對")
	case !localeRe.MatchString(d.Locale) || len(d.Locale) > 20:
		return fieldErr("locale", "語系格式不對")
	case d.County != "" && !countyRe.MatchString(d.County):
		return fieldErr("county", "縣市代碼格式不對")
	}
	if d.Platform != "ios" {
		d.Sandbox = false
	}
	if !soundRe.MatchString(d.Sound) {
		d.Sound = "default"
	}
	return nil
}

func (e *Engine) SaveDevice(ctx context.Context, d Device) error {
	var county, user any
	if d.County != "" {
		county = d.County
	}
	if d.UserID != 0 {
		user = d.UserID
	}
	return e.sys(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM app.push_device WHERE token = $1 AND id <> $2`, d.Token, d.ID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO app.push_device (id, platform, token, sandbox, app_version, locale, county_code, user_id, sound)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (id) DO UPDATE SET platform = EXCLUDED.platform, token = EXCLUDED.token, sandbox = EXCLUDED.sandbox,
			       app_version = EXCLUDED.app_version, locale = EXCLUDED.locale, county_code = EXCLUDED.county_code,
			       user_id = EXCLUDED.user_id, sound = EXCLUDED.sound, last_seen_at = now()`,
			d.ID, d.Platform, d.Token, d.Sandbox, d.AppVersion, d.Locale, county, user, d.Sound)
		return err
	})
}

// SetUserCounty moves every device of the user to the new county.
func (e *Engine) SetUserCounty(ctx context.Context, userID int64, county string) error {
	var c any
	if county != "" {
		c = county
	}
	return e.sys(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE app.push_device SET county_code = $2 WHERE user_id = $1`, userID, c)
		return err
	})
}

func (e *Engine) DeleteDevice(ctx context.Context, id string) error {
	return e.sys(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM app.push_device WHERE id = $1`, strings.ToLower(id))
		return err
	})
}

type Subscription struct {
	Key       string   `json:"key"`
	Threshold *float64 `json:"threshold,omitempty"`
}

// ReplaceSubscriptions swaps the device's subscriptions for the given list.
func (e *Engine) ReplaceSubscriptions(ctx context.Context, device string, subs []Subscription) ([]Subscription, error) {
	device = strings.ToLower(device)
	out := []Subscription{}
	err := e.sys(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE app.push_device SET last_seen_at = now() WHERE id = $1`, device)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNoDevice
		}
		list, err := queryTemplates(ctx, tx, `WHERE enabled`)
		if err != nil {
			return err
		}
		byKey := map[string]Template{}
		for _, t := range list {
			byKey[t.Key] = t
		}
		seen := map[string]bool{}
		for _, s := range subs {
			t, ok := byKey[s.Key]
			if !ok {
				return fieldErr("subscriptions", "沒有這種通知："+s.Key)
			}
			if seen[s.Key] {
				return fieldErr("subscriptions", "重複的通知："+s.Key)
			}
			seen[s.Key] = true
			if s.Threshold != nil && !t.AllowsThreshold(*s.Threshold) {
				if !t.CustomThreshold {
					return fieldErr("subscriptions", s.Key+" 不能自訂門檻")
				}
				return fieldErr("subscriptions", fmt.Sprintf("%s 的門檻要在 %g 到 %g 之間", s.Key, *t.ThresholdMin, *t.ThresholdMax))
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM app.push_subscription WHERE device_id = $1`, device); err != nil {
			return err
		}
		for _, s := range subs {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO app.push_subscription (device_id, template_id, threshold) VALUES ($1, $2, $3)`,
				device, byKey[s.Key].ID, s.Threshold); err != nil {
				return err
			}
			out = append(out, s)
		}
		return nil
	})
	return out, err
}

type TemplateStats struct {
	TemplateID  int64 `json:"template_id"`
	Subscribers int   `json:"subscribers"`
	SentToday   int   `json:"sent_today"`
	FailedToday int   `json:"failed_today"`
}

type DailyStats struct {
	Day         string `json:"day"`
	TemplateKey string `json:"template_key"`
	Sent        int    `json:"sent"`
	Failed      int    `json:"failed"`
}

type Stats struct {
	Devices   int             `json:"devices"`
	Templates []TemplateStats `json:"templates"`
	Daily     []DailyStats    `json:"daily"`
}

func (e *Engine) Stats(ctx context.Context) (*Stats, error) {
	out := &Stats{Templates: []TemplateStats{}, Daily: []DailyStats{}}
	err := e.sys(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM app.push_device`).Scan(&out.Devices); err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, `
			SELECT t.id,
			       (SELECT count(*) FROM app.push_subscription s WHERE s.template_id = t.id),
			       (SELECT count(*) FROM app.push_delivery d WHERE d.template_id = t.id AND d.status = 'sent'
			           AND d.created_at >= date_trunc('day', now() AT TIME ZONE 'Asia/Taipei') AT TIME ZONE 'Asia/Taipei'),
			       (SELECT count(*) FROM app.push_delivery d WHERE d.template_id = t.id AND d.status = 'failed'
			           AND d.created_at >= date_trunc('day', now() AT TIME ZONE 'Asia/Taipei') AT TIME ZONE 'Asia/Taipei')
			  FROM app.push_template t ORDER BY t.id`)
		if err != nil {
			return err
		}
		for rows.Next() {
			var s TemplateStats
			if err := rows.Scan(&s.TemplateID, &s.Subscribers, &s.SentToday, &s.FailedToday); err != nil {
				rows.Close()
				return err
			}
			out.Templates = append(out.Templates, s)
		}
		rows.Close()
		rows, err = tx.QueryContext(ctx, `
			SELECT to_char(created_at AT TIME ZONE 'Asia/Taipei', 'YYYY-MM-DD') AS day, template_key,
			       count(*) FILTER (WHERE status = 'sent'), count(*) FILTER (WHERE status = 'failed')
			  FROM app.push_delivery GROUP BY 1, 2 ORDER BY 1 DESC, 2`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var d DailyStats
			if err := rows.Scan(&d.Day, &d.TemplateKey, &d.Sent, &d.Failed); err != nil {
				return err
			}
			out.Daily = append(out.Daily, d)
		}
		return rows.Err()
	})
	return out, err
}

// ScreenSource reads component data through the site's chart service.
type ScreenSource struct{ Svc *screen.Service }

func (s ScreenSource) Rows(ctx context.Context, slug string) (component.Rows, Meta, error) {
	cat, _, err := s.Svc.Catalog(ctx)
	if err != nil {
		return component.Rows{}, Meta{}, err
	}
	c := cat.Components[slug]
	if c == nil {
		return component.Rows{}, Meta{}, fmt.Errorf("找不到元件 %s", slug)
	}
	res, err := s.Svc.Data(ctx, screen.Request{Slug: slug})
	if err != nil {
		return component.Rows{}, Meta{}, err
	}
	meta := Meta{Unit: c.Unit, Decimals: c.Decimals, Counties: map[string]string{}}
	for _, county := range cat.Counties {
		meta.Counties[county.Code] = county.Name
	}
	return res.Rows, meta, nil
}

// TodayWeather 用天氣 API 的縣市預報給早報
func (s ScreenSource) TodayWeather(ctx context.Context, county string) (TodayWeather, error) {
	w, err := s.Svc.Weather(ctx, county, "")
	if err != nil {
		return TodayWeather{}, err
	}
	now := s.Svc.Now().In(pipeline.Taipei)
	return TodayFrom(w, now), nil
}

// CountyForecast 給天氣變化通知用的縣市預報
func (s ScreenSource) CountyForecast(ctx context.Context, county string) ([]screen.WeatherPeriod, error) {
	return s.Svc.CountyForecast(ctx, county)
}

// Unit returns a component's unit, or "" when it is unknown.
func (s ScreenSource) Unit(ctx context.Context) func(string) string {
	cat, _, err := s.Svc.Catalog(ctx)
	return func(slug string) string {
		if err != nil || cat.Components[slug] == nil {
			return ""
		}
		return cat.Components[slug].Unit
	}
}
