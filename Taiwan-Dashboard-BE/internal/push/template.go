// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package push turns dataset updates into app notifications.
package push

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	TriggerNewItem   = "new_item"
	TriggerThreshold = "threshold"
	TriggerChange    = "change"
	TriggerWeather   = "weather_change"

	ScopeNational = "national"
	ScopeCounty   = "county"

	DirectionUp   = "up"
	DirectionDown = "down"

	maxTitle = 60
	maxBody  = 180
)

type Template struct {
	ID              int64    `json:"id"`
	Key             string   `json:"key"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Component       string   `json:"component_slug"`
	Dataset         string   `json:"dataset_id"`
	Trigger         string   `json:"trigger"`
	Scope           string   `json:"scope"`
	Direction       string   `json:"direction,omitempty"`
	Threshold       *float64 `json:"threshold"`
	ThresholdMin    *float64 `json:"threshold_min"`
	ThresholdMax    *float64 `json:"threshold_max"`
	CustomThreshold bool     `json:"custom_threshold"`
	CooldownMinutes int      `json:"cooldown_minutes"`
	Title           string   `json:"title_template"`
	Body            string   `json:"body_template"`
	Enabled         bool     `json:"enabled"`
	ComponentActive bool     `json:"component_active"`
}

func (t Template) Cooldown() time.Duration { return time.Duration(t.CooldownMinutes) * time.Minute }

var (
	keyRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,39}$`)
	slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,80}$`)
	varRe  = regexp.MustCompile(`\{[^{}]*\}`)
)

var knownVars = map[string]bool{"{county}": true, "{value}": true, "{unit}": true, "{title}": true}

// 不能讓通知看起來像政府的警報
var bannedWords = []string{"國家級警報", "緊急警報", "國家級", "警報訊息", "細胞廣播", "災防告警"}

// CheckText applies the notification wording rules to a title or body template.
func CheckText(s string, limit int) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return errors.New("不能空白")
	}
	if utf8.RuneCountInString(s) > limit {
		return fmt.Errorf("最多 %d 個字", limit)
	}
	for _, w := range bannedWords {
		if strings.Contains(s, w) {
			return fmt.Errorf("不能用「%s」", w)
		}
	}
	if strings.ContainsAny(s, "；;（）()") {
		return errors.New("不要用分號或括號")
	}
	for _, v := range varRe.FindAllString(s, -1) {
		if !knownVars[v] {
			return fmt.Errorf("不認得 %s，可以用 {county} {value} {unit} {title}", v)
		}
	}
	return nil
}

// FieldError points at the field that failed.
type FieldError struct {
	Field   string
	Message string
}

func (e *FieldError) Error() string { return e.Field + "：" + e.Message }

func fieldErr(field, msg string) error { return &FieldError{Field: field, Message: msg} }

func (t *Template) Normalize() {
	t.Key = strings.TrimSpace(t.Key)
	t.Name = strings.TrimSpace(t.Name)
	t.Description = strings.TrimSpace(t.Description)
	t.Component = strings.TrimSpace(t.Component)
	t.Dataset = strings.TrimSpace(t.Dataset)
	t.Title = strings.TrimSpace(t.Title)
	t.Body = strings.TrimSpace(t.Body)
	if t.Trigger != TriggerThreshold {
		t.Direction, t.Threshold, t.ThresholdMin, t.ThresholdMax, t.CustomThreshold = "", nil, nil, nil, false
	}
	if !t.CustomThreshold {
		t.ThresholdMin, t.ThresholdMax = nil, nil
	}
}

func (t Template) Validate() error {
	switch {
	case !keyRe.MatchString(t.Key):
		return fieldErr("key", "用 2 到 40 個小寫英文、數字或連字號")
	case t.Name == "" || utf8.RuneCountInString(t.Name) > 30:
		return fieldErr("name", "填 1 到 30 個字")
	case utf8.RuneCountInString(t.Description) > 80:
		return fieldErr("description", "最多 80 個字")
	case t.Trigger == TriggerWeather && (t.Component != "" || t.Dataset != "" || t.Scope != ScopeCounty):
		return fieldErr("trigger", "天氣變化不用填元件和資料集，範圍要依縣市")
	case t.Trigger != TriggerWeather && !slugRe.MatchString(t.Component):
		return fieldErr("component_slug", "元件代碼格式不對")
	case t.Trigger != TriggerWeather && !slugRe.MatchString(t.Dataset):
		return fieldErr("dataset_id", "資料集代碼格式不對")
	case t.Trigger != TriggerNewItem && t.Trigger != TriggerThreshold && t.Trigger != TriggerChange && t.Trigger != TriggerWeather:
		return fieldErr("trigger", "觸發方式不對")
	case t.Scope != ScopeNational && t.Scope != ScopeCounty:
		return fieldErr("scope", "範圍不對")
	case t.CooldownMinutes < 0 || t.CooldownMinutes > 10080:
		return fieldErr("cooldown_minutes", "冷卻時間要在 0 到 10080 分鐘之間")
	}
	if t.Trigger == TriggerThreshold {
		if t.Direction != DirectionUp && t.Direction != DirectionDown {
			return fieldErr("direction", "選向上或向下")
		}
		if t.Threshold == nil {
			return fieldErr("threshold", "填預設門檻")
		}
		if t.CustomThreshold {
			if t.ThresholdMin == nil || t.ThresholdMax == nil {
				return fieldErr("threshold_min", "填可以自訂的範圍")
			}
			if *t.ThresholdMin > *t.Threshold || *t.Threshold > *t.ThresholdMax {
				return fieldErr("threshold", "預設門檻要在自訂範圍內")
			}
		}
	}
	if err := CheckText(t.Title, maxTitle); err != nil {
		return fieldErr("title_template", err.Error())
	}
	if err := CheckText(t.Body, maxBody); err != nil {
		return fieldErr("body_template", err.Error())
	}
	return nil
}

// AllowsThreshold reports whether a subscriber may pick v.
func (t Template) AllowsThreshold(v float64) bool {
	return t.CustomThreshold && t.ThresholdMin != nil && t.ThresholdMax != nil &&
		v >= *t.ThresholdMin && v <= *t.ThresholdMax
}

type Vars struct {
	County string
	Value  *float64
	Unit   string
	Title  string
}

func FormatValue(v float64, decimals int) string {
	if decimals < 0 || decimals > 6 {
		decimals = 0
	}
	return strconv.FormatFloat(v, 'f', decimals, 64)
}

func Render(tmpl string, v Vars, decimals int) string {
	value := ""
	if v.Value != nil {
		value = FormatValue(*v.Value, decimals)
	}
	r := strings.NewReplacer("{county}", v.County, "{value}", value, "{unit}", v.Unit, "{title}", v.Title)
	out := strings.Join(strings.Fields(r.Replace(tmpl)), " ")
	if utf8.RuneCountInString(out) > maxBody {
		out = string([]rune(out)[:maxBody-1]) + "…"
	}
	return out
}
