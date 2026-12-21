// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"golang.org/x/time/rate"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/db"
	"dashboard.tw/backend/internal/testdb"
)

type fakeSource struct {
	mu   sync.Mutex
	rows component.Rows
}

func (s *fakeSource) set(r component.Rows) {
	s.mu.Lock()
	s.rows = r
	s.mu.Unlock()
}

func (s *fakeSource) Rows(context.Context, string) (component.Rows, Meta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rows, Meta{Unit: "", Decimals: 0, Counties: map[string]string{"63000": "臺北市", "65000": "新北市"}}, nil
}

type fakeSender struct {
	mu   sync.Mutex
	sent []Message
	err  error
}

func (s *fakeSender) Send(_ context.Context, m Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	s.sent = append(s.sent, m)
	return nil
}

type env struct {
	e   *Engine
	src *fakeSource
	ios *fakeSender
	t   *testing.T
}

func newEnv(t *testing.T) env {
	t.Helper()
	raw := testdb.New(t)
	testdb.Component(t, raw, "aqi-by-county", "published")
	app := testdb.App(t, raw)
	src, ios := &fakeSource{}, &fakeSender{}
	e := &Engine{DB: app, Source: src, APNs: ios, Limit: rate.NewLimiter(rate.Inf, 1)}
	return env{e: e, src: src, ios: ios, t: t}
}

func (v env) template(tmpl Template) Template {
	v.t.Helper()
	tmpl.Enabled = true
	if err := v.e.SaveTemplate(context.Background(), &tmpl); err != nil {
		v.t.Fatalf("save template: %v", err)
	}
	return tmpl
}

func (v env) device(id, county string) {
	v.t.Helper()
	d := Device{ID: id, Platform: "ios", Token: "token-" + id[:8], County: county}
	if err := d.Validate(); err != nil {
		v.t.Fatal(err)
	}
	if err := v.e.SaveDevice(context.Background(), d); err != nil {
		v.t.Fatal(err)
	}
}

func (v env) subscribe(id string, subs ...Subscription) {
	v.t.Helper()
	if _, err := v.e.ReplaceSubscriptions(context.Background(), id, subs); err != nil {
		v.t.Fatalf("subscribe: %v", err)
	}
}

func (v env) run(tmpl Template, rows component.Rows) int {
	v.t.Helper()
	v.src.set(rows)
	n, err := v.e.Evaluate(context.Background(), tmpl)
	if err != nil {
		v.t.Fatalf("evaluate: %v", err)
	}
	return n
}

func (v env) drain() []Message {
	v.t.Helper()
	v.ios.mu.Lock()
	v.ios.sent = nil
	v.ios.mu.Unlock()
	for {
		worked, err := v.e.SendNext(context.Background())
		if err != nil {
			v.t.Fatal(err)
		}
		if !worked {
			break
		}
	}
	v.ios.mu.Lock()
	defer v.ios.mu.Unlock()
	return append([]Message(nil), v.ios.sent...)
}

func (v env) exec(q string, args ...any) {
	v.t.Helper()
	if err := db.AsSystem(context.Background(), v.e.DB, func(tx *sql.Tx) error {
		_, err := tx.Exec(q, args...)
		return err
	}); err != nil {
		v.t.Fatal(err)
	}
}

const (
	devA = "11111111-1111-4111-8111-111111111111"
	devB = "22222222-2222-4222-8222-222222222222"
	devC = "33333333-3333-4333-8333-333333333333"
)

func TestThresholdFanout(t *testing.T) {
	v := newEnv(t)
	tmpl := v.template(validTemplate())
	v.device(devA, "63000")
	v.device(devB, "63000")
	v.device(devC, "65000")
	v.subscribe(devA, Subscription{Key: "aqi-high"})
	v.subscribe(devB, Subscription{Key: "aqi-high", Threshold: f(150)})
	v.subscribe(devC, Subscription{Key: "aqi-high"})

	if n := v.run(tmpl, byCounty(map[string]float64{"63000": 80, "65000": 80})); n != 0 {
		t.Fatalf("first run queued %d", n)
	}
	if n := v.run(tmpl, byCounty(map[string]float64{"63000": 120, "65000": 90})); n != 1 {
		t.Fatalf("crossing 100 queued %d", n)
	}
	sent := v.drain()
	if len(sent) != 1 || sent[0].Token != "token-11111111" || sent[0].Title != "臺北市空氣品質變差" || sent[0].Body != "臺北市的 AQI 是 120" {
		t.Fatalf("sent = %+v", sent)
	}
	if n := v.run(tmpl, byCounty(map[string]float64{"63000": 160, "65000": 90})); n != 1 {
		t.Fatalf("crossing 150 queued %d", n)
	}
	if sent := v.drain(); len(sent) != 1 || sent[0].Token != "token-22222222" {
		t.Fatalf("custom threshold sent = %+v", sent)
	}
}

func TestCooldownAndDedupe(t *testing.T) {
	v := newEnv(t)
	tmpl := validTemplate()
	tmpl.Trigger, tmpl.Threshold, tmpl.Direction, tmpl.CustomThreshold = TriggerChange, nil, "", false
	tmpl.ThresholdMin, tmpl.ThresholdMax = nil, nil
	tmpl = v.template(tmpl)
	v.device(devA, "63000")
	v.subscribe(devA, Subscription{Key: tmpl.Key})

	v.run(tmpl, byCounty(map[string]float64{"63000": 0}))
	if n := v.run(tmpl, byCounty(map[string]float64{"63000": 1})); n != 1 {
		t.Fatalf("first change queued %d", n)
	}
	v.drain()
	v.run(tmpl, byCounty(map[string]float64{"63000": 0}))
	if n := v.run(tmpl, byCounty(map[string]float64{"63000": 2})); n != 0 {
		t.Fatalf("inside cooldown queued %d", n)
	}
	v.exec(`UPDATE app.push_delivery SET created_at = now() - interval '4 hours'`)
	v.run(tmpl, byCounty(map[string]float64{"63000": 0}))
	if n := v.run(tmpl, byCounty(map[string]float64{"63000": 3})); n != 1 {
		t.Fatalf("after cooldown queued %d", n)
	}

	ev := Event{Key: "dup-key", County: "63000", Value: f(1)}
	v.exec(`UPDATE app.push_delivery SET created_at = now() - interval '1 day'`)
	err := db.AsSystem(context.Background(), v.e.DB, func(tx *sql.Tx) error {
		for range 2 {
			if _, err := fanout(context.Background(), tx, tmpl, ev, Meta{}); err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE app.push_delivery SET created_at = now() - interval '1 day'`); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var n int
	_ = db.AsSystem(context.Background(), v.e.DB, func(tx *sql.Tx) error {
		return tx.QueryRow(`SELECT count(*) FROM app.push_delivery WHERE event_key = 'dup-key'`).Scan(&n)
	})
	if n != 1 {
		t.Errorf("same event key queued %d times", n)
	}
}

func TestNewItemCountyAndNational(t *testing.T) {
	v := newEnv(t)
	tmpl := validTemplate()
	tmpl.Key, tmpl.Trigger, tmpl.Title, tmpl.Body = "water-outage", TriggerNewItem, "{county}停水", "{title}"
	tmpl.Normalize()
	tmpl = v.template(tmpl)
	v.device(devA, "63000")
	v.device(devB, "65000")
	v.subscribe(devA, Subscription{Key: tmpl.Key})
	v.subscribe(devB, Subscription{Key: tmpl.Key})
	rows := component.Rows{Columns: []string{"id", "title", "county_code"}, Values: [][]any{{"1", "舊公告", "63000"}}}
	v.run(tmpl, rows)
	rows.Values = append(rows.Values, []any{"2", "大安區停水", "63000"})
	if n := v.run(tmpl, rows); n != 1 {
		t.Fatalf("county scope queued %d", n)
	}
	if sent := v.drain(); len(sent) != 1 || sent[0].Token != "token-11111111" || sent[0].Body != "大安區停水" || sent[0].TemplateKey != "water-outage" ||
		sent[0].Component != "aqi-by-county" || sent[0].County != "63000" {
		t.Fatalf("sent = %+v", sent)
	}

	nat := validTemplate()
	nat.Key, nat.Trigger, nat.Scope, nat.Title, nat.Body = "rail-alert", TriggerNewItem, ScopeNational, "鐵路通阻", "{title}"
	nat.Normalize()
	nat = v.template(nat)
	v.subscribe(devB, Subscription{Key: nat.Key})
	rail := component.Rows{Columns: []string{"id", "title"}, Values: [][]any{{"1", "舊消息"}}}
	v.run(nat, rail)
	rail.Values = append(rail.Values, []any{"2", "北迴線恢復通車"})
	if n := v.run(nat, rail); n != 1 {
		t.Fatalf("national queued %d", n)
	}
	if sent := v.drain(); len(sent) != 1 || sent[0].County != "" || sent[0].Component != "aqi-by-county" {
		t.Fatalf("national sent = %+v", sent)
	}
}

func TestTemplateComponentCheck(t *testing.T) {
	v := newEnv(t)
	tmpl := validTemplate()
	tmpl.Component = "no-such-chart"
	var fe *FieldError
	if err := v.e.SaveTemplate(context.Background(), &tmpl); !errors.As(err, &fe) || fe.Field != "component_slug" {
		t.Fatalf("missing component = %v", err)
	}
	v.exec(`INSERT INTO app.component (slug, name, topic, chart_types) VALUES ('draft-chart', 'x', 'aqi', '{BarChart}')`)
	tmpl.Key, tmpl.Component = "draft-one", "draft-chart"
	saved := v.template(tmpl)
	if saved.ComponentActive {
		t.Error("draft component marked active")
	}
	list, err := v.e.Templates(context.Background())
	if err != nil || len(list) != 2 || list[1].Key != "draft-one" || list[1].ComponentActive {
		t.Fatalf("templates = %+v %v", list, err)
	}
}

func TestUnregisteredTokenRemovesDevice(t *testing.T) {
	v := newEnv(t)
	v.device(devA, "63000")
	if err := v.e.QueueTest(context.Background(), devA, "測試", "測試通知"); err != nil {
		t.Fatal(err)
	}
	v.ios.err = ErrUnregistered
	v.drain()
	var devices, failed int
	_ = db.AsSystem(context.Background(), v.e.DB, func(tx *sql.Tx) error {
		_ = tx.QueryRow(`SELECT count(*) FROM app.push_device`).Scan(&devices)
		return tx.QueryRow(`SELECT count(*) FROM app.push_delivery WHERE status = 'failed'`).Scan(&failed)
	})
	if devices != 0 || failed != 1 {
		t.Errorf("devices = %d, failed = %d", devices, failed)
	}
	if err := v.e.QueueTest(context.Background(), devB, "測試", "測試通知"); !errors.Is(err, ErrNoDevice) {
		t.Errorf("unknown device = %v", err)
	}
}

func TestRetryLater(t *testing.T) {
	v := newEnv(t)
	v.device(devA, "")
	_ = v.e.QueueTest(context.Background(), devA, "測試", "測試通知")
	v.ios.err = &RetryError{Err: errors.New("busy")}
	v.drain()
	var status string
	var attempts int
	_ = db.AsSystem(context.Background(), v.e.DB, func(tx *sql.Tx) error {
		return tx.QueryRow(`SELECT status, attempts FROM app.push_delivery`).Scan(&status, &attempts)
	})
	if status != "pending" || attempts != 1 {
		t.Errorf("status = %s, attempts = %d", status, attempts)
	}
}

func TestSubscriptionChecks(t *testing.T) {
	v := newEnv(t)
	v.template(validTemplate())
	v.device(devA, "63000")
	ctx := context.Background()
	var fe *FieldError
	for name, subs := range map[string][]Subscription{
		"unknown":   {{Key: "nope"}},
		"too low":   {{Key: "aqi-high", Threshold: f(10)}},
		"too high":  {{Key: "aqi-high", Threshold: f(500)}},
		"duplicate": {{Key: "aqi-high"}, {Key: "aqi-high"}},
	} {
		if _, err := v.e.ReplaceSubscriptions(ctx, devA, subs); !errors.As(err, &fe) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := v.e.ReplaceSubscriptions(ctx, devB, nil); !errors.Is(err, ErrNoDevice) {
		t.Errorf("missing device = %v", err)
	}
	if err := v.e.DeleteDevice(ctx, devA); err != nil {
		t.Fatal(err)
	}
}

func TestCleanup(t *testing.T) {
	v := newEnv(t)
	v.device(devA, "")
	v.device(devB, "")
	v.exec(`UPDATE app.push_device SET last_seen_at = now() - interval '91 days' WHERE id = $1`, devA)
	v.exec(`INSERT INTO app.app_diagnostic (kind, app_version, os_version, device_model, payload_gz, size, created_at)
		VALUES ('metric', '1', '26', 'iPhone', '\x00', 1, now() - interval '31 days')`)
	if err := v.e.Cleanup(context.Background()); err != nil {
		t.Fatal(err)
	}
	var devices, diags int
	_ = db.AsSystem(context.Background(), v.e.DB, func(tx *sql.Tx) error {
		_ = tx.QueryRow(`SELECT count(*) FROM app.push_device`).Scan(&devices)
		return tx.QueryRow(`SELECT count(*) FROM app.app_diagnostic`).Scan(&diags)
	})
	if devices != 1 || diags != 0 {
		t.Errorf("devices = %d, diagnostics = %d", devices, diags)
	}
	_ = time.Now
}
