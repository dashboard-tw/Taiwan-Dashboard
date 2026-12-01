// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package analytics reads daily page views from the Google Analytics Data API
// and writes them into app.site_visit_daily, replacing the site's own counts for past days.
package analytics

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/jwt"
)

// Start is the first day Google Analytics collected data. Earlier days keep the site's own counts.
var Start = time.Date(2026, 11, 22, 0, 0, 0, 0, taipei)

var taipei = time.FixedZone("Asia/Taipei", 8*3600)

type Client struct {
	Property string
	http     *http.Client
	endpoint string
}

// New reads a service account key file. It returns nil when property or keyFile is empty.
func New(ctx context.Context, property, keyFile string) (*Client, error) {
	if property == "" || keyFile == "" {
		return nil, nil
	}
	b, err := os.ReadFile(keyFile)
	if err != nil {
		return nil, fmt.Errorf("read GA key: %w", err)
	}
	var key struct {
		Email      string `json:"client_email"`
		PrivateKey string `json:"private_key"`
		KeyID      string `json:"private_key_id"`
		TokenURI   string `json:"token_uri"`
	}
	if err := json.Unmarshal(b, &key); err != nil || key.Email == "" || key.PrivateKey == "" {
		return nil, errors.New("GA key is not a service account JSON file")
	}
	if key.TokenURI == "" {
		key.TokenURI = "https://oauth2.googleapis.com/token"
	}
	conf := &jwt.Config{
		Email: key.Email, PrivateKey: []byte(key.PrivateKey), PrivateKeyID: key.KeyID,
		Scopes: []string{"https://www.googleapis.com/auth/analytics.readonly"}, TokenURL: key.TokenURI,
	}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: 30 * time.Second})
	c := conf.Client(ctx)
	c.Timeout = 30 * time.Second
	return &Client{Property: property, http: c, endpoint: "https://analyticsdata.googleapis.com/v1beta"}, nil
}

// DailyViews returns page views per Taipei day from from to to, both inclusive.
// The site's admin and alert test pages are left out.
func (c *Client) DailyViews(ctx context.Context, from, to time.Time) (map[string]int64, error) {
	req := map[string]any{
		"dateRanges": []map[string]string{{"startDate": from.Format(time.DateOnly), "endDate": to.Format(time.DateOnly)}},
		"dimensions": []map[string]string{{"name": "date"}},
		"metrics":    []map[string]string{{"name": "screenPageViews"}},
		"dimensionFilter": map[string]any{"notExpression": map[string]any{"filter": map[string]any{
			"fieldName":    "pagePath",
			"stringFilter": map[string]any{"matchType": "FULL_REGEXP", "value": "/(admin|test)(/.*)?"},
		}}},
		"limit": "10000",
	}
	body, _ := json.Marshal(req)
	url := fmt.Sprintf("%s/properties/%s:runReport", c.endpoint, c.Property)
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	hr.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(hr)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GA runReport: %s: %s", res.Status, strings.TrimSpace(string(b[:min(len(b), 300)])))
	}
	var out struct {
		Rows []struct {
			Dims []struct {
				Value string `json:"value"`
			} `json:"dimensionValues"`
			Metrics []struct {
				Value string `json:"value"`
			} `json:"metricValues"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("GA runReport: %w", err)
	}
	views := map[string]int64{}
	for _, r := range out.Rows {
		if len(r.Dims) != 1 || len(r.Metrics) != 1 || len(r.Dims[0].Value) != 8 {
			continue
		}
		d := r.Dims[0].Value
		n, err := strconv.ParseInt(r.Metrics[0].Value, 10, 64)
		if err != nil {
			continue
		}
		views[d[:4]+"-"+d[4:6]+"-"+d[6:]] = n
	}
	return views, nil
}

// Sync replaces the counts in app.site_visit_daily with GA page views for every day
// from Start to yesterday. Today keeps the site's own live count.
func Sync(ctx context.Context, db *sql.DB, c *Client, now time.Time) (int, error) {
	n := now.In(taipei)
	yesterday := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, taipei).AddDate(0, 0, -1)
	if yesterday.Before(Start) {
		return 0, nil
	}
	views, err := c.DailyViews(ctx, Start, yesterday)
	if err != nil {
		return 0, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op after Commit
	written := 0
	for d := Start; !d.After(yesterday); d = d.AddDate(0, 0, 1) {
		day := d.Format(time.DateOnly)
		v, ok := views[day]
		if !ok {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO app.site_visit_daily (day, visits) VALUES ($1, $2)
			ON CONFLICT (day) DO UPDATE SET visits = EXCLUDED.visits`, day, v); err != nil {
			return 0, err
		}
		written++
	}
	return written, tx.Commit()
}
