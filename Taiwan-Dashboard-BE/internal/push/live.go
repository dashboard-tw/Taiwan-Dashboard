// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"dashboard.tw/backend/internal/pipeline"
)

// OutageState 是停水即時動態的 content-state
type OutageState struct {
	Area     string `json:"area"`
	Reason   string `json:"reason"`
	StartsAt int64  `json:"starts_at"`
	EndsAt   int64  `json:"ends_at"`
	Status   string `json:"status"`
}

// LiveMessage 是一則即時動態推播
type LiveMessage struct {
	Token   string
	Sandbox bool
	Payload map[string]any
}

// LiveSender 送即時動態推播
type LiveSender interface {
	SendLive(ctx context.Context, m LiveMessage) error
}

const (
	maxLivePerDevice = 2
	liveLeadTime     = 3 * time.Hour
	liveDismissAfter = time.Hour
	liveLockID       = 7241001
)

var (
	liveTokenRe = regexp.MustCompile(`^[0-9A-Za-z_\-:.]+$`)
	liveIDRe    = regexp.MustCompile(`^[0-9A-Za-z_\-:.]{1,200}$`)
	districtRe  = regexp.MustCompile(`^(?:臺北市|台北市|新北市|桃園市|臺中市|台中市|臺南市|台南市|高雄市|基隆市|新竹市|嘉義市|新竹縣|苗栗縣|彰化縣|南投縣|雲林縣|嘉義縣|屏東縣|宜蘭縣|花蓮縣|臺東縣|台東縣|澎湖縣|金門縣|連江縣)?([^\s,，、市縣]{1,4}?[區鄉鎮市])`)
)

// LiveToken 是 App 送來的即時動態 token
type LiveToken struct {
	DeviceID   string `json:"device_id"`
	Kind       string `json:"kind"`
	Token      string `json:"token"`
	ActivityID string `json:"activity_id"`
	OutageID   string `json:"outage_id"`
}

func (e *Engine) SaveLiveToken(ctx context.Context, t LiveToken) error {
	if !ValidDeviceID(t.DeviceID) {
		return fieldErr("device_id", "裝置代碼格式不對")
	}
	if len(t.Token) < 8 || len(t.Token) > 4096 || !liveTokenRe.MatchString(t.Token) {
		return fieldErr("token", "token 格式不對")
	}
	switch t.Kind {
	case "start":
	case "update":
		if !liveIDRe.MatchString(t.ActivityID) {
			return fieldErr("activity_id", "activity_id 格式不對")
		}
		if !liveIDRe.MatchString(t.OutageID) {
			return fieldErr("outage_id", "outage_id 格式不對")
		}
	default:
		return fieldErr("kind", "kind 只能是 start 或 update")
	}
	return e.sys(ctx, func(tx *sql.Tx) error {
		if err := e.deviceExists(ctx, tx, t.DeviceID); err != nil {
			return err
		}
		if t.Kind == "start" {
			_, err := tx.ExecContext(ctx, `
				INSERT INTO app.live_activity_start (device_id, token) VALUES ($1, $2)
				ON CONFLICT (device_id) DO UPDATE SET token = EXCLUDED.token, updated_at = now()`, t.DeviceID, t.Token)
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO app.live_outage (device_id, outage_id, activity_id, update_token) VALUES ($1, $2, $3, $4)
			ON CONFLICT (device_id, outage_id) DO UPDATE SET activity_id = EXCLUDED.activity_id,
			       update_token = EXCLUDED.update_token, updated_at = now()`, t.DeviceID, t.OutageID, t.ActivityID, t.Token)
		return err
	})
}

// OutageArea 把停水地區縮短成「西屯區部分地區」
func OutageArea(district, area string) string {
	if d := strings.TrimSpace(district); d != "" {
		if i := strings.IndexAny(d, ",，、"); i > 0 {
			d = d[:i]
		}
		return d + "部分地區"
	}
	if m := districtRe.FindStringSubmatch(strings.TrimSpace(area)); m != nil {
		return m[1] + "部分地區"
	}
	r := []rune(strings.TrimSpace(area))
	if len(r) > 16 {
		return string(r[:16]) + "…"
	}
	return string(r)
}

type liveOutage struct {
	id      string
	county  string
	area    string
	reason  string
	starts  time.Time
	ends    time.Time
	present bool
}

func (o liveOutage) state(now time.Time) OutageState {
	s := OutageState{Area: o.area, Reason: o.reason, StartsAt: o.starts.Unix(), EndsAt: o.ends.Unix(), Status: "outage"}
	if o.starts.After(now) {
		s.Status = "scheduled"
	}
	return s
}

func (o liveOutage) active(now time.Time) bool {
	return o.present && o.ends.After(now) && !o.starts.After(now.Add(liveLeadTime))
}

func hm(t time.Time) string { return t.In(pipeline.Taipei).Format("01/02 15:04") }

// LiveAlert 是即時動態開始時的通知文字
func LiveAlert(s OutageState) (string, string) {
	title := strings.TrimSuffix(s.Area, "部分地區") + "停水"
	ends := time.Unix(s.EndsAt, 0)
	if s.Status == "scheduled" {
		return title, fmt.Sprintf("%s 開始停水，預計 %s 恢復供水。", hm(time.Unix(s.StartsAt, 0)), hm(ends))
	}
	return title, fmt.Sprintf("預計 %s 恢復供水。", hm(ends))
}

// LivePayload 組出即時動態的 APNs 內容
func LivePayload(event, outageID string, s OutageState, now time.Time) map[string]any {
	aps := map[string]any{"timestamp": now.Unix(), "event": event, "content-state": s}
	switch event {
	case "start":
		title, body := LiveAlert(s)
		aps["attributes-type"] = "WaterOutageAttributes"
		aps["attributes"] = map[string]string{"outage_id": outageID}
		aps["alert"] = map[string]string{"title": title, "body": body}
		aps["stale-date"] = s.EndsAt + int64(liveDismissAfter.Seconds())
	case "end":
		aps["dismissal-date"] = now.Add(liveDismissAfter).Unix()
	}
	return map[string]any{"aps": aps}
}

type liveDevice struct {
	id, county, start string
	sandbox           bool
}

type liveRow struct {
	device, outage, token string
	state                 OutageState
	sandbox               bool
}

// RunLiveActivities 開始、更新和結束停水的即時動態
func (e *Engine) RunLiveActivities(ctx context.Context) (int, error) {
	live, ok := e.APNs.(LiveSender)
	if !ok || live == nil {
		return 0, nil
	}
	now := e.now()
	sent := 0
	err := e.sys(ctx, func(tx *sql.Tx) error {
		var locked bool
		if err := tx.QueryRowContext(ctx, `SELECT pg_try_advisory_xact_lock($1)`, liveLockID).Scan(&locked); err != nil || !locked {
			return err
		}
		outages := map[string]liveOutage{}
		rows, err := tx.QueryContext(ctx, `
			SELECT source || ':' || case_id, county_code, coalesce(district, ''), area, coalesce(reason, ''), starts_at, ends_at,
			       last_seen_at >= now() - interval '3 hours'
			  FROM data.water_outage
			 WHERE county_code IS NOT NULL AND source IN ('twc', 'taipei')
			   AND ends_at > now() - interval '2 days' AND starts_at <= now() + make_interval(secs => $1)`, liveLeadTime.Seconds())
		if err != nil {
			return err
		}
		for rows.Next() {
			var o liveOutage
			var district, area string
			if err := rows.Scan(&o.id, &o.county, &district, &area, &o.reason, &o.starts, &o.ends, &o.present); err != nil {
				rows.Close()
				return err
			}
			o.area = OutageArea(district, area)
			outages[o.id] = o
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		send := func(token string, sandbox bool, payload map[string]any) error {
			err := live.SendLive(ctx, LiveMessage{Token: token, Sandbox: sandbox, Payload: payload})
			if err == nil {
				sent++
			}
			return err
		}

		// 更新或結束已經開始的動態
		var started []liveRow
		rows, err = tx.QueryContext(ctx, `
			SELECT l.device_id, l.outage_id, coalesce(l.update_token, ''), l.state, d.sandbox
			  FROM app.live_outage l JOIN app.push_device d ON d.id = l.device_id
			 WHERE l.status = 'started'`)
		if err != nil {
			return err
		}
		for rows.Next() {
			var r liveRow
			var raw []byte
			if err := rows.Scan(&r.device, &r.outage, &r.token, &raw, &r.sandbox); err != nil {
				rows.Close()
				return err
			}
			_ = json.Unmarshal(raw, &r.state)
			started = append(started, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, r := range started {
			o, known := outages[r.outage]
			if known && o.active(now) {
				s := o.state(now)
				if s == r.state || r.token == "" {
					continue
				}
				if err := send(r.token, r.sandbox, LivePayload("update", r.outage, s, now)); err != nil {
					slog.Warn("push: live update", "outage", r.outage, "error", err)
					continue
				}
				b, _ := json.Marshal(s)
				if _, err := tx.ExecContext(ctx, `UPDATE app.live_outage SET state = $3, updated_at = now() WHERE device_id = $1 AND outage_id = $2`,
					r.device, r.outage, b); err != nil {
					return err
				}
				continue
			}
			if r.token != "" {
				s := r.state
				if known {
					s = o.state(now)
				}
				s.Status = "restored"
				if err := send(r.token, r.sandbox, LivePayload("end", r.outage, s, now)); err != nil {
					slog.Warn("push: live end", "outage", r.outage, "error", err)
				}
			}
			if _, err := tx.ExecContext(ctx, `UPDATE app.live_outage SET status = 'ended', updated_at = now() WHERE device_id = $1 AND outage_id = $2`,
				r.device, r.outage); err != nil {
				return err
			}
		}

		// 開始新的動態
		var devices []liveDevice
		rows, err = tx.QueryContext(ctx, `
			SELECT d.id, d.county_code, s.token, d.sandbox
			  FROM app.live_activity_start s JOIN app.push_device d ON d.id = s.device_id
			 WHERE d.platform = 'ios' AND d.county_code IS NOT NULL`)
		if err != nil {
			return err
		}
		for rows.Next() {
			var d liveDevice
			if err := rows.Scan(&d.id, &d.county, &d.start, &d.sandbox); err != nil {
				rows.Close()
				return err
			}
			devices = append(devices, d)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, d := range devices {
			var running int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM app.live_outage WHERE device_id = $1 AND status = 'started'`, d.id).
				Scan(&running); err != nil {
				return err
			}
			for _, o := range sortedOutages(outages, d.county, now) {
				if running >= maxLivePerDevice {
					break
				}
				var seen bool
				if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM app.live_outage WHERE device_id = $1 AND outage_id = $2)`,
					d.id, o.id).Scan(&seen); err != nil {
					return err
				}
				if seen {
					continue
				}
				s := o.state(now)
				if err := send(d.start, d.sandbox, LivePayload("start", o.id, s, now)); err != nil {
					slog.Warn("push: live start", "outage", o.id, "error", err)
					if errors.Is(err, ErrUnregistered) {
						if _, err := tx.ExecContext(ctx, `DELETE FROM app.live_activity_start WHERE device_id = $1`, d.id); err != nil {
							return err
						}
					}
					break
				}
				b, _ := json.Marshal(s)
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO app.live_outage (device_id, outage_id, state) VALUES ($1, $2, $3)
					ON CONFLICT (device_id, outage_id) DO UPDATE SET state = EXCLUDED.state, updated_at = now()`, d.id, o.id, b); err != nil {
					return err
				}
				running++
			}
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM app.live_outage WHERE status = 'ended' AND updated_at < now() - interval '30 days'`)
		return err
	})
	return sent, err
}

func sortedOutages(all map[string]liveOutage, county string, now time.Time) []liveOutage {
	var out []liveOutage
	for _, o := range all {
		if o.county == county && o.active(now) {
			out = append(out, o)
		}
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && (out[j].starts.Before(out[j-1].starts) ||
			(out[j].starts.Equal(out[j-1].starts) && out[j].id < out[j-1].id)); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
