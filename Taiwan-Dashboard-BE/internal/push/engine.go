// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package push

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/db"
)

// Meta describes a component's numbers.
type Meta struct {
	Unit     string
	Decimals int
	Counties map[string]string
}

// Source returns a component's current national rows.
type Source interface {
	Rows(ctx context.Context, slug string) (component.Rows, Meta, error)
}

const (
	maxEventsPerRun = 20
	maxAttempts     = 5
	deviceTTL       = 90 * 24 * time.Hour
	deliveryTTL     = 30 * 24 * time.Hour
	diagnosticTTL   = 30 * 24 * time.Hour
)

var backoff = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour}

type Engine struct {
	DB     *sql.DB
	Source Source
	APNs   Sender
	FCM    Sender
	Limit  *rate.Limiter
	Now    func() time.Time

	once  sync.Once
	queue chan string
	wake  chan struct{}
	wg    sync.WaitGroup
}

func (e *Engine) init() {
	e.once.Do(func() {
		e.queue = make(chan string, 256)
		e.wake = make(chan struct{}, 1)
		if e.Limit == nil {
			e.Limit = rate.NewLimiter(20, 20)
		}
	})
}

func (e *Engine) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

func (e *Engine) sys(ctx context.Context, fn func(*sql.Tx) error) error {
	return db.AsSystem(ctx, e.DB, fn)
}

// Trigger queues a dataset for evaluation without blocking the caller.
func (e *Engine) Trigger(dataset string) {
	if e == nil {
		return
	}
	e.init()
	select {
	case e.queue <- dataset:
	default:
		slog.Warn("push: evaluation queue full", "dataset", dataset)
	}
}

func (e *Engine) poke() {
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

func (e *Engine) Start(ctx context.Context) {
	if e == nil {
		return
	}
	e.init()
	e.wg.Add(4)
	go func() {
		defer e.wg.Done()
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			if n, err := e.RunDigest(ctx); err != nil && ctx.Err() == nil {
				slog.Error("push: digest", "error", err)
			} else if n > 0 {
				slog.Info("push: digest queued", "deliveries", n)
			}
			if n, err := e.RunWeatherChange(ctx); err != nil && ctx.Err() == nil {
				slog.Error("push: weather change", "error", err)
			} else if n > 0 {
				slog.Info("push: weather change queued", "deliveries", n)
			}
			if n, err := e.RunLiveActivities(ctx); err != nil && ctx.Err() == nil {
				slog.Error("push: live activity", "error", err)
			} else if n > 0 {
				slog.Info("push: live activity sent", "pushes", n)
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
	go func() {
		defer e.wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case id := <-e.queue:
				if err := e.EvaluateDataset(ctx, id); err != nil && ctx.Err() == nil {
					slog.Error("push: evaluate", "dataset", id, "error", err)
				}
			}
		}
	}()
	go func() {
		defer e.wg.Done()
		for {
			worked, err := e.SendNext(ctx)
			if err != nil && ctx.Err() == nil {
				slog.Error("push: send", "error", err)
			}
			wait := time.Duration(0)
			if !worked {
				wait = 15 * time.Second
			}
			select {
			case <-ctx.Done():
				return
			case <-e.wake:
			case <-time.After(wait):
			}
		}
	}()
	go func() {
		defer e.wg.Done()
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		for {
			if err := e.Cleanup(ctx); err != nil && ctx.Err() == nil {
				slog.Error("push: cleanup", "error", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}

func (e *Engine) Wait() {
	if e != nil {
		e.wg.Wait()
	}
}

func (e *Engine) EvaluateDataset(ctx context.Context, dataset string) error {
	var list []Template
	err := e.sys(ctx, func(tx *sql.Tx) error {
		var err error
		list, err = queryTemplates(ctx, tx, `WHERE enabled AND dataset_id = $1`, dataset)
		return err
	})
	if err != nil {
		return err
	}
	for _, t := range list {
		n, err := e.Evaluate(ctx, t)
		if err != nil {
			slog.Warn("push: template", "key", t.Key, "error", err)
			continue
		}
		if n > 0 {
			slog.Info("push: queued", "key", t.Key, "deliveries", n)
		}
	}
	return nil
}

// Evaluate compares a template's data with its snapshot and queues deliveries.
func (e *Engine) Evaluate(ctx context.Context, t Template) (int, error) {
	rows, meta, err := e.Source.Rows(ctx, t.Component)
	if err != nil {
		return 0, err
	}
	queued := 0
	err = e.sys(ctx, func(tx *sql.Tx) error {
		var raw []byte
		err := tx.QueryRowContext(ctx, `SELECT state FROM app.push_snapshot WHERE template_id = $1 FOR UPDATE`, t.ID).Scan(&raw)
		var prev *Snapshot
		switch {
		case errors.Is(err, sql.ErrNoRows):
		case err != nil:
			return err
		default:
			prev = &Snapshot{}
			if err := json.Unmarshal(raw, prev); err != nil {
				prev = nil
			}
		}
		events, next, err := Detect(t, prev, rows, e.now())
		if err != nil {
			return err
		}
		state, _ := json.Marshal(next)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO app.push_snapshot (template_id, state, updated_at) VALUES ($1, $2, now())
			ON CONFLICT (template_id) DO UPDATE SET state = EXCLUDED.state, updated_at = now()`, t.ID, state); err != nil {
			return err
		}
		if len(events) > maxEventsPerRun {
			slog.Warn("push: too many events, keeping the newest", "key", t.Key, "events", len(events))
			events = events[len(events)-maxEventsPerRun:]
		}
		for _, ev := range events {
			n, err := fanout(ctx, tx, t, ev, meta)
			if err != nil {
				return err
			}
			queued += n
		}
		return nil
	})
	if queued > 0 {
		e.poke()
	}
	return queued, err
}

func texts(t Template, ev Event, meta Meta) (string, string) {
	v := Vars{County: meta.Counties[ev.County], Value: ev.Value, Unit: meta.Unit, Title: ev.Title}
	return Render(t.Title, v, meta.Decimals), Render(t.Body, v, meta.Decimals)
}

func fanout(ctx context.Context, tx *sql.Tx, t Template, ev Event, meta Meta) (int, error) {
	title, body := texts(t, ev, meta)
	var dir *string
	var prev, cur, def *float64
	if t.Trigger == TriggerThreshold && ev.Prev != nil && ev.Value != nil {
		dir, prev, cur, def = &t.Direction, ev.Prev, ev.Value, t.Threshold
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO app.push_delivery (device_id, template_id, template_key, event_key, county_code, title, body)
		SELECT d.id, $1, $2, $3, $4, $5, $6
		  FROM app.push_subscription s JOIN app.push_device d ON d.id = s.device_id
		 WHERE s.template_id = $1
		   AND ($4 = '' OR d.county_code = $4)
		   AND ($7::text IS NULL OR CASE WHEN $7 = 'down'
		        THEN $8 > coalesce(s.threshold, $10) AND $9 <= coalesce(s.threshold, $10)
		        ELSE $8 < coalesce(s.threshold, $10) AND $9 >= coalesce(s.threshold, $10) END)
		   AND NOT EXISTS (SELECT 1 FROM app.push_delivery x
		                    WHERE x.device_id = d.id AND x.template_id = $1 AND x.county_code = $4
		                      AND x.status <> 'failed' AND x.created_at > now() - make_interval(secs => $11))
		ON CONFLICT (device_id, event_key) DO NOTHING`,
		t.ID, t.Key, ev.Key, ev.County, title, body, dir, prev, cur, def, t.Cooldown().Seconds())
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// SendNext sends one queued delivery.
func (e *Engine) SendNext(ctx context.Context) (bool, error) {
	var (
		id                      int64
		device                  sql.NullString
		key, event, title, body string
		county                  string
		component               sql.NullString
		attempts                int
		platform, token, sound  sql.NullString
		sandbox                 sql.NullBool
	)
	err := e.sys(ctx, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `
			WITH next AS (
			  UPDATE app.push_delivery SET status = 'sending', locked_at = now(), attempts = attempts + 1
			   WHERE id = (SELECT id FROM app.push_delivery
			                WHERE status = 'pending' AND next_attempt_at <= now()
			                ORDER BY next_attempt_at, id LIMIT 1 FOR UPDATE SKIP LOCKED)
			  RETURNING id, device_id, template_id, template_key, event_key, county_code, title, body, attempts)
			SELECT n.id, n.device_id, n.template_key, n.event_key, n.county_code, t.component_slug, n.title, n.body, n.attempts,
			       d.platform, d.token, d.sandbox, d.sound
			  FROM next n LEFT JOIN app.push_device d ON d.id = n.device_id
			  LEFT JOIN app.push_template t ON t.id = n.template_id`).
			Scan(&id, &device, &key, &event, &county, &component, &title, &body, &attempts, &platform, &token, &sandbox, &sound)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !token.Valid {
		return true, e.finish(ctx, id, "failed", "裝置已刪除")
	}
	var s Sender
	switch platform.String {
	case "ios":
		s = e.APNs
	case "android":
		s = e.FCM
	}
	if s == nil {
		return true, e.finish(ctx, id, "failed", ErrNotConfigured.Error())
	}
	if err := e.Limit.Wait(ctx); err != nil {
		return true, err
	}
	sendCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	err = s.Send(sendCtx, Message{Token: token.String, Sandbox: sandbox.Bool, Title: title, Body: body, TemplateKey: key, EventKey: event,
		Component: component.String, County: county, Sound: sound.String})
	if err == nil {
		return true, e.finish(ctx, id, "sent", "")
	}
	if errors.Is(err, ErrUnregistered) {
		if derr := e.sys(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `DELETE FROM app.push_device WHERE id = $1`, device.String)
			return err
		}); derr != nil {
			return true, derr
		}
		return true, e.finish(ctx, id, "failed", err.Error())
	}
	var retry *RetryError
	if !errors.As(err, &retry) || attempts >= maxAttempts {
		return true, e.finish(ctx, id, "failed", err.Error())
	}
	wait := backoff[min(attempts, len(backoff))-1]
	if retry.After > 0 {
		wait = retry.After + time.Second
	}
	return true, e.sys(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			UPDATE app.push_delivery SET status = 'pending', locked_at = NULL, last_error = left($2, 500),
			       next_attempt_at = now() + make_interval(secs => $3)
			 WHERE id = $1`, id, err.Error(), wait.Seconds())
		return err
	})
}

func (e *Engine) finish(ctx context.Context, id int64, status, reason string) error {
	return e.sys(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			UPDATE app.push_delivery SET status = $2, last_error = left($3, 500), locked_at = NULL,
			       sent_at = CASE WHEN $2 = 'sent' THEN now() END
			 WHERE id = $1`, id, status, reason)
		return err
	})
}

// Cleanup releases stuck sends and drops data past its keeping period.
func (e *Engine) Cleanup(ctx context.Context) error {
	return e.sys(ctx, func(tx *sql.Tx) error {
		for _, q := range []struct {
			sql string
			arg time.Duration
		}{
			{`UPDATE app.push_delivery SET status = 'pending', locked_at = NULL
			   WHERE status = 'sending' AND locked_at < now() - make_interval(secs => $1)`, 10 * time.Minute},
			{`DELETE FROM app.push_device WHERE last_seen_at < now() - make_interval(secs => $1)`, deviceTTL},
			{`DELETE FROM app.push_delivery WHERE created_at < now() - make_interval(secs => $1)`, deliveryTTL},
			{`DELETE FROM app.app_diagnostic WHERE created_at < now() - make_interval(secs => $1)`, diagnosticTTL},
		} {
			if _, err := tx.ExecContext(ctx, q.sql, q.arg.Seconds()); err != nil {
				return err
			}
		}
		return nil
	})
}

// Preview renders what the template would send with the current data.
type PreviewItem struct {
	County string `json:"county"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

func (e *Engine) Preview(ctx context.Context, t Template) ([]PreviewItem, error) {
	if t.Trigger == TriggerWeather {
		return e.previewWeatherChange(ctx)
	}
	rows, meta, err := e.Source.Rows(ctx, t.Component)
	if err != nil {
		return nil, err
	}
	var events []Event
	if t.Trigger == TriggerNewItem {
		list, err := items(t, rows)
		if err != nil {
			return nil, err
		}
		for i := len(list) - 1; i >= 0 && len(events) < 3; i-- {
			events = append(events, Event{County: list[i].county, Title: list[i].title})
		}
	} else {
		vals, err := values(t, rows)
		if err != nil {
			return nil, err
		}
		for county, v := range vals {
			if len(events) == 3 {
				break
			}
			v := v
			events = append(events, Event{County: county, Value: &v})
		}
	}
	out := make([]PreviewItem, 0, len(events))
	for _, ev := range events {
		title, body := texts(t, ev, meta)
		out = append(out, PreviewItem{County: meta.Counties[ev.County], Title: title, Body: body})
	}
	return out, nil
}

// QueueTest queues one notification for one device.
func (e *Engine) QueueTest(ctx context.Context, device, title, body string) error {
	return e.QueueTestAs(ctx, device, "", title, body)
}

// QueueTestAs 送一則測試通知。template 是 weather-change 時，App 收到的 template 和 county 跟真的天氣變化通知一樣
func (e *Engine) QueueTestAs(ctx context.Context, device, template, title, body string) error {
	if template != "" && template != WeatherChangeKey {
		return fieldErr("template", "測試通知只能用 weather-change")
	}
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	var n int64
	err := e.sys(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			INSERT INTO app.push_delivery (device_id, template_id, template_key, event_key, county_code, title, body)
			SELECT d.id, t.id, coalesce(t.key, 'test'), $2, CASE WHEN t.id IS NULL THEN '' ELSE coalesce(d.county_code, '') END, $3, $4
			  FROM app.push_device d LEFT JOIN app.push_template t ON t.key = $5 AND $5 <> ''
			 WHERE d.id = $1`,
			device, "test:"+hex.EncodeToString(b), title, body, template)
		if err != nil {
			return err
		}
		n, _ = res.RowsAffected()
		return nil
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNoDevice
	}
	e.init()
	e.poke()
	return nil
}

var ErrNoDevice = errors.New("找不到這台裝置")
