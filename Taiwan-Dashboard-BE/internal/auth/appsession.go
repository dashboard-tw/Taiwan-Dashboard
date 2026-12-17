// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package auth

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"dashboard.tw/backend/internal/db"
)

const (
	AppAccessTTL  = time.Hour
	AppRefreshTTL = 90 * 24 * time.Hour
	AppCodeTTL    = 60 * time.Second
	AppNonceTTL   = 15 * time.Minute
)

var (
	ErrRefreshReused = errors.New("refresh token reused")
	ErrNonceUsed     = errors.New("nonce already used")
)

type AppTokens struct {
	AccessToken   string    `json:"access_token"`
	AccessExpires time.Time `json:"access_expires_at"`
	RefreshToken  string    `json:"refresh_token"`
	RefreshExpire time.Time `json:"refresh_expires_at"`
}

func ValidAppClient(client string) bool { return client == "ios" || client == "android" }

func AppDeviceName(client string) string {
	if client == "android" {
		return "Android App"
	}
	return "iPhone App"
}

func (s *Store) CreateAppSession(ctx context.Context, userID int64, client, ip string) (AppTokens, error) {
	if !ValidAppClient(client) {
		return AppTokens{}, fmt.Errorf("app session: bad client %q", client)
	}
	id, err1 := NewToken()
	refresh, err2 := NewToken()
	if err := errors.Join(err1, err2); err != nil {
		return AppTokens{}, err
	}
	now, name := s.now(), AppDeviceName(client)
	t := AppTokens{RefreshToken: refresh, RefreshExpire: now.Add(AppRefreshTTL)}
	newDevice := false
	err := db.AsSystem(ctx, s.DB, func(tx *sql.Tx) error {
		if s.OnEvent != nil {
			var err error
			if newDevice, err = unseenDevice(ctx, tx, userID, name); err != nil {
				return err
			}
		}
		var sessionID int64
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO app.session (id_hash, user_id, expires_at, ip, user_agent, last_seen_at, client, refresh_hash)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
			HashToken(id), userID, t.RefreshExpire, ipOrNil(ip), name, now, client, HashToken(refresh)).Scan(&sessionID); err != nil {
			return fmt.Errorf("create app session: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE app.users SET last_login_at = now() WHERE id = $1`, userID); err != nil {
			return err
		}
		return s.issueAccess(ctx, tx, sessionID, &t)
	})
	if err != nil {
		return AppTokens{}, err
	}
	if newDevice {
		s.emit(ctx, Event{Kind: EventNewDevice, UserID: userID, IP: ip, UserAgent: name})
	}
	return t, nil
}

func (s *Store) issueAccess(ctx context.Context, tx *sql.Tx, sessionID int64, t *AppTokens) error {
	access, err := NewToken()
	if err != nil {
		return err
	}
	now := s.now()
	t.AccessToken, t.AccessExpires = access, now.Add(AppAccessTTL)
	if _, err := tx.ExecContext(ctx, `DELETE FROM app.app_access_token WHERE session_id = $1 AND expires_at < $2`, sessionID, now); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO app.app_access_token (token_hash, session_id, expires_at) VALUES ($1, $2, $3)`,
		HashToken(access), sessionID, t.AccessExpires)
	return err
}

type AppSession struct {
	User      User
	SessionID int64
	Client    string
}

func (s *Store) LookupAppAccess(ctx context.Context, token string) (*AppSession, error) {
	if token == "" || len(token) > 100 {
		return nil, ErrNoSession
	}
	var a AppSession
	now := s.now()
	err := db.AsSystem(ctx, s.DB, func(tx *sql.Tx) error {
		var lastSeen sql.NullTime
		if err := tx.QueryRowContext(ctx, `
			SELECT u.id, u.display_name, u.role, s.created_at, s.last_seen_at, s.id, s.client
			  FROM app.app_access_token t
			  JOIN app.session s ON s.id = t.session_id
			  JOIN app.users u ON u.id = s.user_id
			 WHERE t.token_hash = $1 AND t.expires_at > $2
			   AND s.revoked_at IS NULL AND s.expires_at > $2
			   AND u.status = 'active'`, HashToken(token), now).
			Scan(&a.User.ID, &a.User.DisplayName, &a.User.Role, &a.User.SignedInAt, &lastSeen, &a.SessionID, &a.Client); err != nil {
			return err
		}
		if lastSeen.Valid && now.Sub(lastSeen.Time) < LastSeenInterval {
			return nil
		}
		_, err := tx.ExecContext(ctx, `UPDATE app.session SET last_seen_at = $2 WHERE id = $1`, a.SessionID, now)
		return err
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoSession
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) RefreshApp(ctx context.Context, refresh string) (AppTokens, *User, error) {
	if refresh == "" || len(refresh) > 100 {
		return AppTokens{}, nil, ErrNoSession
	}
	hash, now := HashToken(refresh), s.now()
	var t AppTokens
	var u User
	reused := false
	err := db.AsSystem(ctx, s.DB, func(tx *sql.Tx) error {
		var sessionID int64
		err := tx.QueryRowContext(ctx, `
			SELECT s.id, u.id, u.display_name, u.role
			  FROM app.session s JOIN app.users u ON u.id = s.user_id
			 WHERE s.refresh_hash = $1 AND s.revoked_at IS NULL AND s.expires_at > $2 AND u.status = 'active'
			 FOR UPDATE OF s`, hash, now).Scan(&sessionID, &u.ID, &u.DisplayName, &u.Role)
		if errors.Is(err, sql.ErrNoRows) {
			var stolen int64
			err := tx.QueryRowContext(ctx, `SELECT session_id FROM app.app_refresh_used WHERE token_hash = $1`, hash).Scan(&stolen)
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNoSession
			}
			if err != nil {
				return err
			}
			reused = true
			return revokeAppSession(ctx, tx, stolen)
		}
		if err != nil {
			return err
		}
		next, err := NewToken()
		if err != nil {
			return err
		}
		t.RefreshToken, t.RefreshExpire = next, now.Add(AppRefreshTTL)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO app.app_refresh_used (token_hash, session_id) VALUES ($1, $2)`, hash, sessionID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE app.session SET refresh_hash = $2, expires_at = $3, last_seen_at = $4 WHERE id = $1`,
			sessionID, HashToken(next), t.RefreshExpire, now); err != nil {
			return err
		}
		return s.issueAccess(ctx, tx, sessionID, &t)
	})
	if reused {
		return AppTokens{}, nil, ErrRefreshReused
	}
	if err != nil {
		return AppTokens{}, nil, err
	}
	return t, &u, nil
}

func revokeAppSession(ctx context.Context, tx *sql.Tx, sessionID int64) error {
	if _, err := tx.ExecContext(ctx, `
		UPDATE app.session SET revoked_at = now(), refresh_hash = NULL WHERE id = $1 AND revoked_at IS NULL`, sessionID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM app.app_access_token WHERE session_id = $1`, sessionID)
	return err
}

func (s *Store) RevokeAppSession(ctx context.Context, sessionID int64) error {
	return db.AsSystem(ctx, s.DB, func(tx *sql.Tx) error { return revokeAppSession(ctx, tx, sessionID) })
}

func (s *Store) SaveAppCode(ctx context.Context, userID int64, challenge, client string, created bool) (string, error) {
	code, err := NewToken()
	if err != nil {
		return "", err
	}
	err = db.AsSystem(ctx, s.DB, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO app.app_auth_code (code_hash, user_id, challenge, client, created, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6)`, HashToken(code), userID, challenge, client, created, s.now().Add(AppCodeTTL))
		return err
	})
	return code, err
}

type AppCode struct {
	UserID  int64
	Client  string
	Created bool
}

func (s *Store) TakeAppCode(ctx context.Context, code, verifier string) (*AppCode, error) {
	if code == "" || len(code) > 100 || len(verifier) < 43 || len(verifier) > 128 {
		return nil, ErrNoSession
	}
	var out AppCode
	var challenge string
	var expires time.Time
	err := db.AsSystem(ctx, s.DB, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `
			DELETE FROM app.app_auth_code WHERE code_hash = $1
			RETURNING user_id, client, created, challenge, expires_at`, HashToken(code)).
			Scan(&out.UserID, &out.Client, &out.Created, &challenge, &expires)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoSession
	}
	if err != nil {
		return nil, err
	}
	if !expires.After(s.now()) || subtle.ConstantTimeCompare([]byte(PKCEChallenge(verifier)), []byte(challenge)) != 1 {
		return nil, ErrNoSession
	}
	return &out, nil
}

func (s *Store) UseNonce(ctx context.Context, nonceHash []byte) error {
	var inserted bool
	err := db.AsSystem(ctx, s.DB, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `
			INSERT INTO app.app_nonce (nonce_hash, expires_at) VALUES ($1, $2)
			ON CONFLICT DO NOTHING RETURNING true`, nonceHash, s.now().Add(AppNonceTTL)).Scan(&inserted)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNonceUsed
	}
	return err
}
