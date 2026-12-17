// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package cli

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"dashboard.tw/backend/internal/api"
	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/component"
	"dashboard.tw/backend/internal/config"
	"dashboard.tw/backend/internal/db"
	"dashboard.tw/backend/internal/hooks"
	"dashboard.tw/backend/internal/mail"
	"dashboard.tw/backend/internal/notify"
	"dashboard.tw/backend/internal/opendata"
	"dashboard.tw/backend/internal/pipeline"
	"dashboard.tw/backend/internal/screen"
)

func newServeCmd(version string) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start the HTTP API",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if err := cfg.RequireDatabase(); err != nil {
				return err
			}
			if err := cfg.RequireProductionEnv(); err != nil {
				return err
			}
			readerURL, fallback, err := cfg.ReaderURL()
			if err != nil {
				return err
			}
			gdb, err := db.Connect(cfg.DatabaseURL)
			if err != nil {
				return err
			}
			defer db.Close(gdb)
			appDB, err := gdb.DB()
			if err != nil {
				return err
			}
			role := cfg.ServeRole
			if role != "" {
				slog.Info("serving one part of the site", "role", role)
			}
			if role == api.RoleAPI || role == api.RoleMCP || role == api.RoleNotify {
				appDB.SetMaxOpenConns(6)
				appDB.SetMaxIdleConns(3)
			}

			var bypass bool
			if err := appDB.QueryRowContext(cmd.Context(),
				`SELECT rolsuper OR rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&bypass); err != nil {
				slog.Warn("cannot check the database role", "error", err)
			} else if bypass && cfg.Env == config.EnvProduction {
				return errors.New("DATABASE_URL must not use a superuser or BYPASSRLS role")
			} else if bypass {
				slog.Warn("DATABASE_URL uses a superuser or BYPASSRLS role: row level security is not enforced")
			}

			openDB, err := sql.Open("pgx", cfg.DatabaseURL)
			if err != nil {
				return fmt.Errorf("open data database: %w", err)
			}
			defer openDB.Close()
			openDB.SetMaxOpenConns(10)
			openDB.SetMaxIdleConns(3)
			if role == api.RoleMCP {
				openDB.SetMaxOpenConns(5)
			}
			openDB.SetConnMaxIdleTime(5 * time.Minute)

			readerDB, err := sql.Open("pgx", readerURL)
			if err != nil {
				return fmt.Errorf("open reader database: %w", err)
			}
			defer readerDB.Close()
			readerDB.SetMaxOpenConns(10)
			readerDB.SetMaxIdleConns(5)
			if role == api.RoleAPI || role == api.RoleMCP || role == api.RoleNotify {
				readerDB.SetMaxOpenConns(5)
				readerDB.SetMaxIdleConns(2)
			}
			readerDB.SetConnMaxIdleTime(5 * time.Minute)
			if fallback {
				slog.Warn("READER_DATABASE_URL not set: component queries switch the DATABASE_URL session to dashboard_reader (development only)")
			}
			checkCtx, cancel := context.WithTimeout(cmd.Context(), 5*time.Second)
			err = component.VerifyReader(checkCtx, readerDB)
			cancel()
			if errors.Is(err, component.ErrUnsafeReader) {
				return err
			}
			if err != nil {
				slog.Warn("cannot check the reader role yet", "error", err)
			}

			reader := &component.Verified{Exec: &component.Executor{DB: readerDB}}
			svc := screen.New(appDB, reader)
			engine, err := pushEngine(cmd.Context(), cfg, appDB, svc)
			if err != nil {
				return err
			}
			// 推播只由資料庫所在主機的 notify 比對和送出
			runsPush := engine != nil && !cfg.SharedDatabase && (role == "" || role == api.RoleNotify)

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			listener := &db.Listener{
				DatabaseURL: cfg.DatabaseURL,
				Channels:    []string{pipeline.DatasetChannel, component.ConfigChannel},
				OnNotify: func(channel, payload string) {
					if channel == pipeline.DatasetChannel {
						svc.DatasetUpdated(payload)
						if runsPush {
							engine.Trigger(payload)
						}
					} else {
						svc.ConfigUpdated()
					}
				},
				OnConnect: svc.Reset,
				Logger:    slog.Default(),
			}
			if role != api.RoleNotify || runsPush {
				go listener.Run(ctx)
			}

			pipelines := map[string]pipeline.Pipeline{}
			var runOrder []string
			for _, s := range registry(cfg) {
				id := s.pipeline.Dataset().ID
				if _, dup := pipelines[id]; !dup {
					runOrder = append(runOrder, id)
				}
				pipelines[id] = s.pipeline
			}
			// 手動抓取交給 worker，網站本身不持有上游金鑰
			runDataset := func(ctx context.Context, id string) (pipeline.Result, error) {
				if _, ok := pipelines[id]; !ok {
					return pipeline.Result{}, api.ErrUnknownDataset
				}
				return pipeline.RequestRun(context.WithoutCancel(ctx), appDB, id, time.Second, 2*time.Minute, time.Hour)
			}
			if cfg.SharedDatabase {
				runDataset = nil
				slog.Warn("DATABASE_SHARED is on: connected to a database another machine owns; manual pipeline runs are disabled")
			}

			if cfg.Env == config.EnvProduction {
				gin.SetMode(gin.ReleaseMode)
			}
			oauth := auth.ConfiguredOAuth(cfg.GitHubClientID, cfg.GitHubClientSecret, cfg.GoogleClientID, cfg.GoogleClientSecret)
			if cfg.Apple.Enabled() {
				apple, err := auth.Apple(cfg.Apple)
				if err != nil {
					return err
				}
				oauth = append(oauth, apple)
			}
			for _, p := range oauth {
				slog.Info("sign-in provider enabled", "provider", p.ID)
			}
			if err := cfg.RequireEmailKey(); err != nil {
				return err
			}
			emails, err := emailVault(cfg)
			if err != nil {
				return err
			}
			if emails == nil && len(oauth) > 0 {
				slog.Warn("EMAIL_KEY is not set: accounts will keep no email")
			}
			var imageProxy *url.URL
			if cfg.ImageProxyURL != "" {
				u, err := url.Parse(cfg.ImageProxyURL)
				if err != nil || u.Scheme == "" || u.Host == "" {
					return fmt.Errorf("IMAGE_PROXY_URL is not a URL: %q", cfg.ImageProxyURL)
				}
				imageProxy = u
				slog.Info("weather images missing here come from another server", "url", u.Redacted())
			}
			store := &auth.Store{DB: appDB, Emails: emails}
			notifier, err := newNotifier(cfg, store)
			if err != nil {
				return err
			}
			var sealer hooks.Sealer
			if emails != nil {
				sealer = emails
			}
			if v := os.Getenv("DISCORD_LINK_EMOJIS"); v != "" {
				emojis, err := hooks.ParseEmojis(v)
				if err != nil {
					return err
				}
				hooks.DiscordEmojis = emojis
			}
			dispatcher := hooks.NewDispatcher(appDB, sealer)
			if notifier != nil {
				notifier.Hooks = dispatcher
			}
			defer func() {
				stop()
				notifier.Wait()
				dispatcher.Wait()
				engine.Wait()
			}()
			// 寄信和通知只由資料庫所在主機的 notify 負責
			if !cfg.SharedDatabase && (role == "" || role == api.RoleNotify) {
				notifier.Start(ctx)
				dispatcher.Start(ctx)
			}
			if runsPush {
				engine.Start(ctx)
			}
			if cfg.ClientIPHeader == "" && cfg.Env == config.EnvProduction {
				slog.Warn("CLIENT_IP_HEADER is not set; behind a proxy every visitor shares one rate limit")
			}
			router := api.NewRouter(api.Deps{
				DB:             gormPinger{gdb},
				Version:        version,
				Screen:         svc,
				ClientIPHeader: cfg.ClientIPHeader,
				Auth: api.AuthDeps{
					Store:            store,
					Notify:           notifier,
					Hooks:            dispatcher,
					MailWebhookToken: cfg.Mail.WebhookToken,
					TurnstileSiteKey: cfg.TurnstileSiteKey,
					TurnstileSecret:  cfg.TurnstileSecret,
					Providers:        auth.Providers(cfg.AuthDevLogin, cfg.Env == config.EnvProduction, oauth...),
					OAuth:            oauth,
					Origins:          cfg.Origins,
					Secure:           cfg.Env == config.EnvProduction,
				},
				Admin:             api.AdminDeps{RunDataset: runDataset, RunOrder: runOrder, Reader: reader.Query, Push: engine},
				OpenData:          &opendata.Service{DB: openDB},
				DownloadDir:       cfg.DownloadDir,
				DownloadStore:     r2Client(cfg),
				ImageDir:          cfg.ImageDir,
				ImageProxy:        imageProxy,
				WebDir:            cfg.WebDir,
				Indexable:         cfg.SiteIndexable,
				AppleAppID:        cfg.AppleAppID,
				AppleAppStoreID:   cfg.AppleAppStoreID,
				AndroidPackage:    cfg.AndroidPackage,
				AndroidCertSHA256: cfg.AndroidCertSHA256,
				AppAccess:         appAccess(cfg, appDB),
				AppPush:           appPush(engine, svc, appDB),
				AppleVerifier:     appleVerifier(cfg),
				Role:              role,
			})
			if cfg.WebDir != "" {
				slog.Info("serving the frontend", "dir", cfg.WebDir, "indexable", cfg.SiteIndexable)
			}
			if cfg.AuthDevLogin {
				slog.Warn("AUTH_DEV_LOGIN is on: anyone who can reach this server can sign in as the administrator (development only)")
			}
			return serveHTTP(ctx, cfg.HTTPAddr, router)
		},
	}
}

func serveHTTP(ctx context.Context, addr string, handler http.Handler) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

type gormPinger struct{ gdb *gorm.DB }

func (p gormPinger) Ping(ctx context.Context) error {
	return db.Ping(ctx, p.gdb, 2*time.Second)
}

func newNotifier(cfg config.Config, store *auth.Store) (*notify.Notifier, error) {
	site := "https://dashboard.tw"
	if len(cfg.Origins) > 0 {
		site = cfg.Origins[0]
	}
	m := cfg.Mail
	var sender mail.Sender
	switch m.Mode {
	case "smtp":
		s, err := mail.NewSMTP(mail.Config{Host: m.SMTPHost, Port: m.SMTPPort, User: m.SMTPUser, Password: m.SMTPPassword, From: m.From, FromName: m.FromName})
		if err != nil {
			return nil, err
		}
		sender = s
	case "brevo":
		b, err := mail.NewBrevo(m.BrevoAPIKey, m.From, m.FromName)
		if err != nil {
			return nil, err
		}
		b.Sandbox = m.Sandbox
		sender = b
	default:
		slog.Info("MAIL_MODE is not set: notification emails are off")
		return nil, nil
	}
	if store.Emails == nil {
		slog.Warn("MAIL_MODE is set but EMAIL_KEY is not: there are no addresses to send to")
	}
	n := notify.New(sender, store, site)
	n.DailyLimit = m.DailyLimit
	n.Sandbox = m.Sandbox
	store.OnEvent = n.OnEvent
	slog.Info("notification emails are on", "mode", m.Mode, "from", m.From, "daily_limit", m.DailyLimit, "sandbox", m.Sandbox)
	if m.Sandbox {
		slog.Warn("MAIL_SANDBOX is on: Brevo checks each request but sends nothing")
	}
	return n, nil
}
