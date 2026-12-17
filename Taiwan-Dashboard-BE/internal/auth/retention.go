// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package auth

import (
	"context"
	"database/sql"
	"time"

	"dashboard.tw/backend/internal/db"
)

const (
	SessionRetention       = 30 * 24 * time.Hour
	AuditIPRetention       = 90 * 24 * time.Hour
	AuditRetention         = 365 * 24 * time.Hour
	RunRetention           = 90 * 24 * time.Hour
	DeletedClientRetention = 90 * 24 * time.Hour
	MailRetention          = 30 * 24 * time.Hour

	UnusedOAuthClientRetention = 30 * 24 * time.Hour
)

type Purged struct {
	Sessions, AuditIPs, OAuthLogins, Audit, Runs, Clients int64
}

func Purge(ctx context.Context, sqlDB *sql.DB, now time.Time) (Purged, error) {
	var p Purged
	err := db.AsSystem(ctx, sqlDB, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			DELETE FROM app.session WHERE LEAST(expires_at, COALESCE(revoked_at, expires_at)) < $1`,
			now.Add(-SessionRetention))
		if err != nil {
			return err
		}
		p.Sessions, _ = res.RowsAffected()
		res, err = tx.ExecContext(ctx, `
			UPDATE app.audit_log SET ip = NULL WHERE ip IS NOT NULL AND created_at < $1`,
			now.Add(-AuditIPRetention))
		if err != nil {
			return err
		}
		p.AuditIPs, _ = res.RowsAffected()
		res, err = tx.ExecContext(ctx, `DELETE FROM app.audit_log WHERE created_at < $1`, now.Add(-AuditRetention))
		if err != nil {
			return err
		}
		p.Audit, _ = res.RowsAffected()
		res, err = tx.ExecContext(ctx, `
			DELETE FROM app.pipeline_run WHERE started_at < $1 AND status <> 'running'`, now.Add(-RunRetention))
		if err != nil {
			return err
		}
		p.Runs, _ = res.RowsAffected()
		res, err = tx.ExecContext(ctx, `
			DELETE FROM app.api_key WHERE revoked_at < $1`, now.Add(-DeletedClientRetention))
		if err != nil {
			return err
		}
		p.Clients, _ = res.RowsAffected()
		res, err = tx.ExecContext(ctx, `DELETE FROM app.oauth_login WHERE expires_at < $1`, now)
		if err != nil {
			return err
		}
		p.OAuthLogins, _ = res.RowsAffected()
		if _, err = tx.ExecContext(ctx, `DELETE FROM app.identity_link WHERE expires_at < $1`, now); err != nil {
			return err
		}
		for _, q := range []string{
			`DELETE FROM app.app_access_token WHERE expires_at < $1`,
			`DELETE FROM app.app_auth_code WHERE expires_at < $1`,
			`DELETE FROM app.app_nonce WHERE expires_at < $1`,
		} {
			if _, err = tx.ExecContext(ctx, q, now); err != nil {
				return err
			}
		}
		if _, err = tx.ExecContext(ctx, `
			DELETE FROM app.mail_queue
			 WHERE (status IN ('sent', 'skipped') AND created_at < $1) OR (status = 'failed' AND created_at < $2)`,
			now.Add(-MailRetention), now.Add(-RunRetention)); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `
			DELETE FROM app.notify_outbox
			 WHERE (status = 'sent' AND created_at < $1) OR (status = 'failed' AND created_at < $2)`,
			now.Add(-MailRetention), now.Add(-RunRetention)); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM app.carried_usage WHERE day < $1::date`, now.Add(-24*time.Hour)); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM app.api_usage_warning WHERE day < $1::date`, now.Add(-7*24*time.Hour)); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM app.oauth_code WHERE expires_at < $1`, now); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM app.oauth_refresh WHERE expires_at < $1`, now); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM app.api_token WHERE expires_at < $1`, now); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `
			DELETE FROM app.oauth_client c
			 WHERE coalesce(c.last_used_at, c.created_at) < $1
			   AND NOT EXISTS (SELECT 1 FROM app.api_key k WHERE k.oauth_client_id = c.id)`,
			now.Add(-UnusedOAuthClientRetention)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM app.api_token WHERE expires_at < $1`, now)
		return err
	})
	return p, err
}
