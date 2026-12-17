// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"dashboard.tw/backend/internal/appattest"
	"dashboard.tw/backend/internal/db"
)

const (
	appTokenHeader = "X-App-Token"
	appTokenTTL    = time.Hour
	challengeTTL   = 5 * time.Minute
)

// AppAccess lets the native apps reach the chart API.
type AppAccess struct {
	Verifier  *appattest.Verifier
	Secret    []byte
	DevSecret string
	DB        *sql.DB
	Now       func() time.Time
}

func (a *AppAccess) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

func (a *AppAccess) mac(kind string, parts ...[]byte) []byte {
	h := hmac.New(sha256.New, a.Secret)
	h.Write([]byte(kind))
	for _, p := range parts {
		h.Write(p)
	}
	return h.Sum(nil)[:16]
}

var b64 = base64.RawURLEncoding

func (a *AppAccess) newChallenge() string {
	body := make([]byte, 24)
	binary.BigEndian.PutUint64(body, uint64(a.now().Unix()))
	_, _ = rand.Read(body[8:])
	return b64.EncodeToString(append(body, a.mac("challenge", body)...))
}

func (a *AppAccess) checkChallenge(s string) bool {
	raw, err := b64.DecodeString(s)
	if err != nil || len(raw) != 40 {
		return false
	}
	body, sig := raw[:24], raw[24:]
	if !hmac.Equal(sig, a.mac("challenge", body)) {
		return false
	}
	at := time.Unix(int64(binary.BigEndian.Uint64(body)), 0)
	age := a.now().Sub(at)
	return age >= -time.Minute && age <= challengeTTL
}

func (a *AppAccess) newToken(subject []byte) (string, time.Time) {
	exp := a.now().Add(appTokenTTL).Truncate(time.Second)
	body := binary.BigEndian.AppendUint64(nil, uint64(exp.Unix()))
	body = append(body, subject[:8]...)
	return b64.EncodeToString(append(body, a.mac("token", body)...)), exp
}

func (a *AppAccess) checkToken(s string) bool {
	_, ok := a.tokenSubject(s)
	return ok
}

func (a *AppAccess) tokenSubject(s string) ([]byte, bool) {
	raw, err := b64.DecodeString(s)
	if err != nil || len(raw) != 32 {
		return nil, false
	}
	body, sig := raw[:16], raw[16:]
	if !hmac.Equal(sig, a.mac("token", body)) {
		return nil, false
	}
	return body[8:16], a.now().Before(time.Unix(int64(binary.BigEndian.Uint64(body)), 0))
}

const appSubjectKey = "app_subject"

// mustAppToken accepts only requests with a valid app token.
func (a *AppAccess) mustAppToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		var subject []byte
		ok := false
		if a != nil {
			subject, ok = a.tokenSubject(c.GetHeader(appTokenHeader))
		}
		if !ok {
			writeError(c, http.StatusUnauthorized, "app_token_invalid", "通行證無效或已過期")
			return
		}
		c.Set(appSubjectKey, subject)
		c.Next()
	}
}

// requireAppToken rejects a request that carries an app token that is not valid.
// Requests without the header pass through.
func (a *AppAccess) requireAppToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		if t := c.GetHeader(appTokenHeader); t != "" && (a == nil || !a.checkToken(t)) {
			writeError(c, http.StatusUnauthorized, "app_token_invalid", "通行證無效或已過期")
			return
		}
		c.Next()
	}
}

func registerAppAccess(v1 *gin.RouterGroup, a *AppAccess) {
	g := v1.Group("/app", private(), newLimiter(30, 10).middleware())
	if a.Verifier != nil && a.DB != nil {
		g.GET("/challenge", a.challenge)
		g.POST("/attest", a.attest)
		g.POST("/token", a.token)
	}
	if len(a.DevSecret) >= 32 {
		g.POST("/dev-token", a.devToken)
	}
}

func (a *AppAccess) challenge(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"challenge": a.newChallenge()})
}

type attestRequest struct {
	KeyID       string `json:"key_id"`
	Challenge   string `json:"challenge"`
	Attestation string `json:"attestation"`
	Assertion   string `json:"assertion"`
}

func decodeStd(s string) ([]byte, error) {
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawURLEncoding.DecodeString(s)
}

func (a *AppAccess) readRequest(c *gin.Context, field func(attestRequest) string) ([]byte, []byte, []byte, bool) {
	var req attestRequest
	if err := c.ShouldBindJSON(&req); err != nil || !a.checkChallenge(req.Challenge) {
		writeError(c, http.StatusBadRequest, "app_challenge_invalid", "挑戰碼無效或已過期")
		return nil, nil, nil, false
	}
	keyID, err1 := decodeStd(req.KeyID)
	payload, err2 := decodeStd(field(req))
	if err1 != nil || err2 != nil || len(keyID) != 32 || len(payload) == 0 || len(payload) > 16<<10 {
		writeError(c, http.StatusBadRequest, "app_request_invalid", "請求格式不正確")
		return nil, nil, nil, false
	}
	sum := sha256.Sum256([]byte(req.Challenge))
	return keyID, payload, sum[:], true
}

func (a *AppAccess) attest(c *gin.Context) {
	keyID, att, cdh, ok := a.readRequest(c, func(r attestRequest) string { return r.Attestation })
	if !ok {
		return
	}
	key, err := a.Verifier.VerifyAttestation(keyID, att, cdh)
	if err != nil {
		writeError(c, http.StatusUnauthorized, "app_attest_failed", "裝置驗證沒有通過")
		return
	}
	der, err := x509.MarshalPKIXPublicKey(key.PublicKey)
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal", "暫時無法處理")
		return
	}
	err = db.AsSystem(c.Request.Context(), a.DB, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(c.Request.Context(), `
			INSERT INTO app.attest_keys (key_id, public_key, environment) VALUES ($1, $2, $3)
			ON CONFLICT (key_id) DO NOTHING`, keyID, der, key.Environment)
		return err
	})
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal", "暫時無法處理")
		return
	}
	c.Status(http.StatusNoContent)
}

var errKeyUnknown = errors.New("unknown key")

func (a *AppAccess) token(c *gin.Context) {
	keyID, assertion, cdh, ok := a.readRequest(c, func(r attestRequest) string { return r.Assertion })
	if !ok {
		return
	}
	ctx := c.Request.Context()
	err := db.AsSystem(ctx, a.DB, func(tx *sql.Tx) error {
		var der []byte
		var env string
		var last int64
		err := tx.QueryRowContext(ctx, `
			SELECT public_key, environment, counter FROM app.attest_keys
			 WHERE key_id = $1 AND revoked_at IS NULL FOR UPDATE`, keyID).Scan(&der, &env, &last)
		if errors.Is(err, sql.ErrNoRows) {
			return errKeyUnknown
		}
		if err != nil {
			return err
		}
		if env == appattest.EnvDevelopment && !a.Verifier.AllowDev {
			return errKeyUnknown
		}
		pk, err := x509.ParsePKIXPublicKey(der)
		pub, ok := pk.(*ecdsa.PublicKey)
		if err != nil || !ok {
			return errKeyUnknown
		}
		n, err := a.Verifier.VerifyAssertion(pub, assertion, cdh, uint32(last))
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE app.attest_keys SET counter = $2, last_used_at = now() WHERE key_id = $1`, keyID, int64(n))
		return err
	})
	switch {
	case errors.Is(err, errKeyUnknown):
		writeError(c, http.StatusUnauthorized, "app_key_unknown", "請重新驗證裝置")
		return
	case errors.Is(err, appattest.ErrInvalid):
		writeError(c, http.StatusUnauthorized, "app_attest_failed", "裝置驗證沒有通過")
		return
	case err != nil:
		writeError(c, http.StatusInternalServerError, "internal", "暫時無法處理")
		return
	}
	t, exp := a.newToken(keyID)
	c.JSON(http.StatusOK, gin.H{"token": t, "expires_at": exp.UTC().Format(time.RFC3339)})
}

func (a *AppAccess) devToken(c *gin.Context) {
	got := strings.TrimSpace(c.GetHeader("X-App-Dev-Secret"))
	if subtle.ConstantTimeCompare([]byte(got), []byte(a.DevSecret)) != 1 {
		writeError(c, http.StatusUnauthorized, "app_dev_secret_invalid", "開發用密鑰不正確")
		return
	}
	sum := sha256.Sum256([]byte("dev"))
	t, exp := a.newToken(sum[:])
	c.JSON(http.StatusOK, gin.H{"token": t, "expires_at": exp.UTC().Format(time.RFC3339)})
}
