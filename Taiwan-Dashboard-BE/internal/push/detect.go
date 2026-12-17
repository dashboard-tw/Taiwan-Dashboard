// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"dashboard.tw/backend/internal/component"
)

// Snapshot is what a template saw last time.
type Snapshot struct {
	Values map[string]float64 `json:"values,omitempty"`
	Items  []string           `json:"items,omitempty"`
}

// Event is one change worth telling subscribers about.
type Event struct {
	Key    string
	County string
	Title  string
	Prev   *float64
	Value  *float64
}

const maxItems = 5000

var errNoCounty = errors.New("這個元件的資料沒有縣市欄位")

func column(rows component.Rows, names ...string) int {
	for _, n := range names {
		for i, c := range rows.Columns {
			if c == n {
				return i
			}
		}
	}
	return -1
}

func cell(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case []byte:
		return string(x)
	case time.Time:
		return x.UTC().Format(time.RFC3339)
	default:
		return fmt.Sprint(x)
	}
}

func num(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, !math.IsNaN(x) && !math.IsInf(x, 0)
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int32:
		return float64(x), true
	case int64:
		return float64(x), true
	case string:
		f, err := strconv.ParseFloat(x, 64)
		return f, err == nil
	case []byte:
		f, err := strconv.ParseFloat(string(x), 64)
		return f, err == nil
	}
	return 0, false
}

// values reads one number per county, or a single national number under "".
func values(t Template, rows component.Rows) (map[string]float64, error) {
	data := column(rows, "data")
	if data < 0 {
		return nil, errors.New("這個元件的資料沒有 data 欄位")
	}
	out := map[string]float64{}
	if t.Scope == ScopeCounty {
		cc := column(rows, "county_code")
		if cc < 0 {
			return nil, errNoCounty
		}
		for _, r := range rows.Values {
			if v, ok := num(r[data]); ok {
				out[cell(r[cc])] += v
			}
		}
		return out, nil
	}
	for i := len(rows.Values) - 1; i >= 0; i-- {
		if v, ok := num(rows.Values[i][data]); ok {
			out[""] = v
			break
		}
	}
	return out, nil
}

type item struct {
	id, county, title string
}

func items(t Template, rows component.Rows) ([]item, error) {
	id := column(rows, "id", "item_id")
	title := column(rows, "title", "name", "x_axis")
	cc := column(rows, "county_code")
	if t.Scope == ScopeCounty && cc < 0 {
		return nil, errNoCounty
	}
	out := make([]item, 0, len(rows.Values))
	for _, r := range rows.Values {
		var it item
		if id >= 0 {
			it.id = cell(r[id])
		} else {
			parts := make([]string, len(r))
			for i, v := range r {
				parts[i] = cell(v)
			}
			sum := sha256.Sum256([]byte(strings.Join(parts, "\x1f")))
			it.id = hex.EncodeToString(sum[:12])
		}
		if title >= 0 {
			it.title = cell(r[title])
		}
		if cc >= 0 {
			it.county = cell(r[cc])
		}
		out = append(out, it)
	}
	return out, nil
}

// Detect compares the rows with the last snapshot. The first run only records.
func Detect(t Template, prev *Snapshot, rows component.Rows, now time.Time) ([]Event, Snapshot, error) {
	if t.Trigger == TriggerNewItem {
		list, err := items(t, rows)
		if err != nil {
			return nil, Snapshot{}, err
		}
		next := Snapshot{Items: make([]string, 0, len(list))}
		seen := map[string]bool{}
		if prev != nil {
			for _, id := range prev.Items {
				seen[id] = true
			}
		}
		var events []Event
		for _, it := range list {
			if len(next.Items) < maxItems {
				next.Items = append(next.Items, it.id)
			}
			if prev == nil || seen[it.id] {
				continue
			}
			seen[it.id] = true
			county := it.county
			if t.Scope == ScopeNational {
				county = ""
			}
			events = append(events, Event{Key: eventKey(t.Key, county, it.id), County: county, Title: it.title})
		}
		sort.Strings(next.Items)
		return events, next, nil
	}

	cur, err := values(t, rows)
	if err != nil {
		return nil, Snapshot{}, err
	}
	next := Snapshot{Values: cur}
	if prev == nil {
		return nil, next, nil
	}
	keys := make([]string, 0, len(cur))
	for k := range cur {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	stamp := now.UTC().Format("200601021504")
	var events []Event
	for _, county := range keys {
		v := cur[county]
		old, had := prev.Values[county]
		if !had {
			continue
		}
		fire := false
		switch t.Trigger {
		case TriggerThreshold:
			fire = (t.Direction == DirectionUp && v > old) || (t.Direction == DirectionDown && v < old)
		case TriggerChange:
			fire = v > old
		}
		if !fire {
			continue
		}
		o, n := old, v
		events = append(events, Event{
			Key:    eventKey(t.Key, county, fmt.Sprintf("%g>%g@%s", old, v, stamp)),
			County: county, Prev: &o, Value: &n,
		})
	}
	return events, next, nil
}

// Crosses reports whether moving from prev to cur passes the threshold.
func Crosses(direction string, prev, cur, threshold float64) bool {
	if direction == DirectionDown {
		return prev > threshold && cur <= threshold
	}
	return prev < threshold && cur >= threshold
}

func eventKey(key, county, id string) string {
	k := key + ":" + county + ":" + id
	if len(k) > 200 {
		sum := sha256.Sum256([]byte(id))
		k = key + ":" + county + ":" + hex.EncodeToString(sum[:16])
	}
	return k
}
