// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package r2

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// AWS 文件的 presigned URL 範例。
func TestPresignGetMatchesAWSExample(t *testing.T) {
	c := &Client{
		Endpoint:  "https://examplebucket.s3.amazonaws.com",
		AccessKey: "AKIA" + "IOSFODNN7EXAMPLE",
		SecretKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		Region:    "us-east-1",
		Now:       func() time.Time { return time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC) },
	}
	got, err := c.PresignGet("test.txt", 24*time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(got, "X-Amz-Signature=aeeed9bbccd4d02ee5c0109b86d86835f995330da4c265957d157751f604d404") {
		t.Errorf("signature mismatch: %s", got)
	}
}

func TestPresignGetExtraParams(t *testing.T) {
	c := &Client{Endpoint: "https://acc.r2.cloudflarestorage.com", Bucket: "b", AccessKey: "k", SecretKey: "s"}
	got, err := c.PresignGet("aqi_obs/2026-10.csv.gz", 5*time.Minute, url.Values{
		"response-content-disposition": {`attachment; filename="aqi_obs-2026-10.csv.gz"`},
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if u.Path != "/b/aqi_obs/2026-10.csv.gz" || u.Query().Get("X-Amz-Expires") != "300" ||
		u.Query().Get("response-content-disposition") != `attachment; filename="aqi_obs-2026-10.csv.gz"` {
		t.Errorf("url %s", got)
	}
	if strings.Contains(u.RawQuery, "+") {
		t.Errorf("spaces must be %%20: %s", u.RawQuery)
	}
}

func TestPut(t *testing.T) {
	var gotPath, gotType, gotAuth, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotPath, gotType, gotAuth, gotBody = r.URL.Path, r.Header.Get("Content-Type"), r.Header.Get("Authorization"), string(b)
		if strings.Contains(r.URL.Path, "fail") {
			http.Error(w, "<Error>denied</Error>", http.StatusForbidden)
		}
	}))
	defer srv.Close()
	c := &Client{Endpoint: srv.URL, Bucket: "b", AccessKey: "k", SecretKey: "s"}
	if err := c.Put(context.Background(), "x/2026-10.csv.gz", "application/gzip", []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/b/x/2026-10.csv.gz" || gotType != "application/gzip" || gotBody != "hello" ||
		!strings.HasPrefix(gotAuth, "AWS4-HMAC-SHA256 Credential=k/") ||
		!strings.Contains(gotAuth, "SignedHeaders=host;x-amz-content-sha256;x-amz-date") {
		t.Errorf("path %q type %q auth %q body %q", gotPath, gotType, gotAuth, gotBody)
	}
	if err := c.Put(context.Background(), "fail", "text/plain", nil); err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("err = %v", err)
	}
}
