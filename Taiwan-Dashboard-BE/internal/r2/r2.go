// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// Package r2 是 Cloudflare R2 的最小 S3 用戶端：上傳物件和產生有期限的下載網址。
package r2

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	Endpoint  string // https://<account>.r2.cloudflarestorage.com
	Bucket    string
	AccessKey string
	SecretKey string
	Region    string // R2 用 auto
	HTTP      *http.Client
	Now       func() time.Time
}

func (c *Client) region() string {
	if c.Region == "" {
		return "auto"
	}
	return c.Region
}

func (c *Client) now() time.Time {
	if c.Now != nil {
		return c.Now().UTC()
	}
	return time.Now().UTC()
}

func (c *Client) objectURL(key string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimRight(c.Endpoint, "/"))
	if err != nil {
		return nil, err
	}
	p := "/" + key
	if c.Bucket != "" {
		p = "/" + c.Bucket + p
	}
	u.Path = p
	u.RawPath = encodePath(p)
	return u, nil
}

func (c *Client) Put(ctx context.Context, key, contentType string, body []byte) error {
	u, err := c.objectURL(key)
	if err != nil {
		return err
	}
	t := c.now()
	payload := sha256Hex(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, u.String(), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.ContentLength = int64(len(body))
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Amz-Content-Sha256", payload)
	req.Header.Set("X-Amz-Date", t.Format("20060102T150405Z"))
	headers := map[string]string{
		"host":                 u.Host,
		"x-amz-content-sha256": payload,
		"x-amz-date":           t.Format("20060102T150405Z"),
	}
	sig, signed, scope := c.sign(http.MethodPut, u.EscapedPath(), "", headers, payload, t)
	req.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		c.AccessKey, scope, signed, sig))
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 2 * time.Minute}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return fmt.Errorf("上傳 %s：%w", key, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("上傳 %s：HTTP %d %s", key, resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

// PresignGet 產生一個在 expires 內有效的下載網址。extra 是額外的查詢參數，例如 response-content-disposition。
func (c *Client) PresignGet(key string, expires time.Duration, extra url.Values) (string, error) {
	u, err := c.objectURL(key)
	if err != nil {
		return "", err
	}
	t := c.now()
	q := url.Values{}
	for k, v := range extra {
		q[k] = v
	}
	q.Set("X-Amz-Algorithm", "AWS4-HMAC-SHA256")
	q.Set("X-Amz-Credential", c.AccessKey+"/"+c.scope(t))
	q.Set("X-Amz-Date", t.Format("20060102T150405Z"))
	q.Set("X-Amz-Expires", strconv.Itoa(int(expires.Seconds())))
	q.Set("X-Amz-SignedHeaders", "host")
	query := canonicalQuery(q)
	sig, _, _ := c.sign(http.MethodGet, u.EscapedPath(), query, map[string]string{"host": u.Host}, "UNSIGNED-PAYLOAD", t)
	u.RawQuery = query + "&X-Amz-Signature=" + sig
	return u.String(), nil
}

func (c *Client) scope(t time.Time) string {
	return t.Format("20060102") + "/" + c.region() + "/s3/aws4_request"
}

func (c *Client) sign(method, path, query string, headers map[string]string, payload string, t time.Time) (sig, signed, scope string) {
	names := make([]string, 0, len(headers))
	for k := range headers {
		names = append(names, k)
	}
	sort.Strings(names)
	var ch strings.Builder
	for _, k := range names {
		ch.WriteString(k + ":" + strings.TrimSpace(headers[k]) + "\n")
	}
	signed = strings.Join(names, ";")
	canonical := strings.Join([]string{method, path, query, ch.String(), signed, payload}, "\n")
	scope = c.scope(t)
	toSign := strings.Join([]string{"AWS4-HMAC-SHA256", t.Format("20060102T150405Z"), scope, sha256Hex([]byte(canonical))}, "\n")
	k := hmacSHA256([]byte("AWS4"+c.SecretKey), t.Format("20060102"))
	k = hmacSHA256(k, c.region())
	k = hmacSHA256(k, "s3")
	k = hmacSHA256(k, "aws4_request")
	return hex.EncodeToString(hmacSHA256(k, toSign)), signed, scope
}

func canonicalQuery(q url.Values) string {
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		vs := append([]string(nil), q[k]...)
		sort.Strings(vs)
		for _, v := range vs {
			parts = append(parts, uriEncode(k, true)+"="+uriEncode(v, true))
		}
	}
	return strings.Join(parts, "&")
}

func encodePath(p string) string { return uriEncode(p, false) }

func uriEncode(s string, slash bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case 'A' <= ch && ch <= 'Z', 'a' <= ch && ch <= 'z', '0' <= ch && ch <= '9', ch == '-', ch == '_', ch == '.', ch == '~':
			b.WriteByte(ch)
		case ch == '/' && !slash:
			b.WriteByte(ch)
		default:
			fmt.Fprintf(&b, "%%%02X", ch)
		}
	}
	return b.String()
}

func hmacSHA256(key []byte, s string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(s))
	return h.Sum(nil)
}

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
