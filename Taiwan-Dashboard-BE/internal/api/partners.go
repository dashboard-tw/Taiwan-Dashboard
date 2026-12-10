// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"math/big"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"

	"dashboard.tw/backend/internal/auth"
	"dashboard.tw/backend/internal/db"
)

const badgeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

var (
	partnerGroups = []string{"founder", "data", "hosting", "tech", "support", "referral", "other"}
	badgeKinds    = []string{"ops", "data", "tech"}
	badgeKindName = map[string]string{"ops": "營運協力", "data": "資料協力", "tech": "技術協力"}
	badgeCodeRe   = regexp.MustCompile(`^[A-HJ-NP-Z2-9]{12}$`)
	partnerURLRe  = regexp.MustCompile(`^https://[^\s]{1,200}$`)
	staticLogoRe  = regexp.MustCompile(`^/partners/[a-z0-9-]{1,40}\.(png|svg|webp|jpg)$`)
)

type partnerBadge struct {
	Code         string     `json:"code"`
	Kind         string     `json:"kind"`
	IssuedAt     time.Time  `json:"issued_at"`
	RevokedAt    *time.Time `json:"revoked_at"`
	RevokeReason string     `json:"revoke_reason,omitempty"`
}

type partnerMember struct {
	UserID      int64     `json:"user_id"`
	DisplayName string    `json:"display_name"`
	AddedAt     time.Time `json:"added_at"`
}

type partnerRow struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Group       string          `json:"group"`
	Description string          `json:"description"`
	URL         string          `json:"url"`
	Logo        string          `json:"logo"`
	LogoURL     string          `json:"logo_url"`
	LogoRound   bool            `json:"logo_round"`
	Listed      bool            `json:"listed"`
	Sort        int             `json:"sort"`
	Badges      []partnerBadge  `json:"badges"`
	Members     []partnerMember `json:"members,omitempty"`
}

func logoURL(logo string) string {
	if appImageName.MatchString(logo) {
		return "/api/v1/app-images/" + logo
	}
	return logo
}

func loadPartners(c *gin.Context, tx *sql.Tx, where string, args ...any) ([]partnerRow, error) {
	ctx := c.Request.Context()
	rows, err := tx.QueryContext(ctx, `
		SELECT id, name, grp, description, url, logo, logo_round, listed, sort
		  FROM app.partner WHERE `+where+` ORDER BY sort, id`, args...)
	if err != nil {
		return nil, err
	}
	list := []partnerRow{}
	index := map[int64]int{}
	for rows.Next() {
		var p partnerRow
		if err := rows.Scan(&p.ID, &p.Name, &p.Group, &p.Description, &p.URL, &p.Logo, &p.LogoRound, &p.Listed, &p.Sort); err != nil {
			rows.Close()
			return nil, err
		}
		p.LogoURL = logoURL(p.Logo)
		p.Badges = []partnerBadge{}
		index[p.ID] = len(list)
		list = append(list, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	brows, err := tx.QueryContext(ctx, `
		SELECT partner_id, code, kind, issued_at, revoked_at, revoke_reason
		  FROM app.partner_badge ORDER BY revoked_at IS NOT NULL, issued_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer brows.Close()
	for brows.Next() {
		var pid int64
		var b partnerBadge
		if err := brows.Scan(&pid, &b.Code, &b.Kind, &b.IssuedAt, &b.RevokedAt, &b.RevokeReason); err != nil {
			return nil, err
		}
		if i, ok := index[pid]; ok {
			list[i].Badges = append(list[i].Badges, b)
		}
	}
	return list, brows.Err()
}

func publicPartners(dbh *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var list []partnerRow
		err := db.AsSystem(c.Request.Context(), dbh, func(tx *sql.Tx) error {
			var err error
			list, err = loadPartners(c, tx, "listed")
			return err
		})
		if err != nil {
			adminFail(c, err)
			return
		}
		for i := range list {
			list[i].Logo = ""
			active := []partnerBadge{}
			for _, b := range list[i].Badges {
				if b.RevokedAt == nil {
					active = append(active, b)
				}
			}
			list[i].Badges = active
		}
		c.Header("Cache-Control", "public, max-age=300")
		writeData(c, http.StatusOK, list, nil)
	}
}

type publicBadgeOut struct {
	partnerBadge
	Partner struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		URL         string `json:"url"`
	} `json:"partner"`
}

func publicBadge(dbh *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		code := strings.ToUpper(c.Param("code"))
		if !badgeCodeRe.MatchString(code) {
			writeError(c, http.StatusNotFound, "not_found", "找不到這個徽章")
			return
		}
		ctx := c.Request.Context()
		var out publicBadgeOut
		err := db.AsSystem(ctx, dbh, func(tx *sql.Tx) error {
			return tx.QueryRowContext(ctx, `
				SELECT b.code, b.kind, b.issued_at, b.revoked_at, p.name, p.description, p.url
				  FROM app.partner_badge b JOIN app.partner p ON p.id = b.partner_id
				 WHERE b.code = $1`, code).Scan(&out.Code, &out.Kind, &out.IssuedAt, &out.RevokedAt,
				&out.Partner.Name, &out.Partner.Description, &out.Partner.URL)
		})
		if errors.Is(err, sql.ErrNoRows) {
			c.Header("Cache-Control", "public, max-age=60")
			writeError(c, http.StatusNotFound, "not_found", "找不到這個徽章")
			return
		}
		if err != nil {
			adminFail(c, err)
			return
		}
		c.Header("Cache-Control", "public, max-age=60")
		writeData(c, http.StatusOK, out, nil)
	}
}

func registerAdminPartners(g *gin.RouterGroup, h adminHandlers, recent gin.HandlerFunc) {
	g.GET("/partners", h.partners)
	g.POST("/partners", recent, h.createPartner)
	g.PUT("/partners/:id", recent, h.updatePartner)
	g.DELETE("/partners/:id", recent, h.deletePartner)
	g.PUT("/partners/:id/logo", recent, h.uploadPartnerLogo)
	g.POST("/partners/:id/badges", recent, h.issueBadge)
	g.POST("/partner-badges/:code/revoke", recent, h.revokeBadge)
	g.POST("/partners/:id/members", recent, h.addPartnerMember)
	g.DELETE("/partners/:id/members/:user", recent, h.removePartnerMember)
	g.GET("/partner-applications", h.partnerApplications)
	g.POST("/partner-applications/:id/approve", recent, h.approveApplication)
	g.POST("/partner-applications/:id/reject", recent, h.rejectApplication)
	g.POST("/partner-applications/:id/request-info", recent, h.requestApplicationInfo)
}

func (h adminHandlers) partners(c *gin.Context) {
	if _, ok := mustAdmin(c); !ok {
		return
	}
	var list []partnerRow
	err := db.AsSystem(c.Request.Context(), h.db, func(tx *sql.Tx) error {
		var err error
		if list, err = loadPartners(c, tx, "true"); err != nil {
			return err
		}
		index := map[int64]int{}
		for i, p := range list {
			index[p.ID] = i
			list[i].Members = []partnerMember{}
		}
		rows, err := tx.QueryContext(c.Request.Context(), `
			SELECT m.partner_id, m.user_id, u.display_name, m.created_at
			  FROM app.partner_member m JOIN app.users u ON u.id = m.user_id ORDER BY m.created_at`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pid int64
			var m partnerMember
			if err := rows.Scan(&pid, &m.UserID, &m.DisplayName, &m.AddedAt); err != nil {
				return err
			}
			if i, ok := index[pid]; ok {
				list[i].Members = append(list[i].Members, m)
			}
		}
		return rows.Err()
	})
	if err != nil {
		adminFail(c, err)
		return
	}
	writeData(c, http.StatusOK, list, nil)
}

type partnerInput struct {
	Name        string `json:"name"`
	Group       string `json:"group"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Logo        string `json:"logo"`
	LogoRound   bool   `json:"logo_round"`
	Listed      bool   `json:"listed"`
	Sort        int    `json:"sort"`
}

func (in *partnerInput) validate(c *gin.Context) bool {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.URL = strings.TrimSpace(in.URL)
	in.Logo = strings.TrimSpace(in.Logo)
	switch {
	case in.Name == "" || utf8.RuneCountInString(in.Name) > 60:
		writeError(c, http.StatusBadRequest, "invalid_name", "名稱要 1 到 60 個字")
	case !slices.Contains(partnerGroups, in.Group):
		writeError(c, http.StatusBadRequest, "invalid_group", "請選擇分類")
	case utf8.RuneCountInString(in.Description) > 120:
		writeError(c, http.StatusBadRequest, "invalid_description", "說明最多 120 個字")
	case in.URL != "" && !partnerURLRe.MatchString(in.URL):
		writeError(c, http.StatusBadRequest, "invalid_url", "網址要用 https:// 開頭")
	case in.Logo != "" && !staticLogoRe.MatchString(in.Logo) && !appImageName.MatchString(in.Logo):
		writeError(c, http.StatusBadRequest, "invalid_logo", "logo 格式錯誤")
	case in.Sort < 0 || in.Sort > 100000:
		writeError(c, http.StatusBadRequest, "invalid_sort", "排序要 0 到 100000")
	default:
		return true
	}
	return false
}

func partnerParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusNotFound, "not_found", "找不到這個合作夥伴")
		return 0, false
	}
	return id, true
}

func notFoundPartner(c *gin.Context) {
	writeError(c, http.StatusNotFound, "not_found", "找不到這個合作夥伴")
}

func (h adminHandlers) createPartner(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	var in partnerInput
	if !bindJSON(c, &in) || !in.validate(c) {
		return
	}
	ctx := c.Request.Context()
	var id int64
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `
			INSERT INTO app.partner (name, grp, description, url, logo, logo_round, listed, sort)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
			in.Name, in.Group, in.Description, in.URL, in.Logo, in.LogoRound, in.Listed, in.Sort).Scan(&id)
	})
	if err != nil {
		adminFail(c, err)
		return
	}
	h.audit(ctx, u.ID, c, "partner.create", "partner:"+strconv.FormatInt(id, 10), map[string]any{"name": in.Name})
	writeData(c, http.StatusCreated, gin.H{"id": id}, nil)
}

func (h adminHandlers) updatePartner(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := partnerParam(c)
	if !ok {
		return
	}
	var in partnerInput
	if !bindJSON(c, &in) || !in.validate(c) {
		return
	}
	ctx := c.Request.Context()
	var old string
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `SELECT logo FROM app.partner WHERE id = $1 FOR UPDATE`, id).Scan(&old); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			UPDATE app.partner SET name = $2, grp = $3, description = $4, url = $5, logo = $6,
			       logo_round = $7, listed = $8, sort = $9, updated_at = now()
			 WHERE id = $1`, id, in.Name, in.Group, in.Description, in.URL, in.Logo, in.LogoRound, in.Listed, in.Sort)
		return err
	})
	if errors.Is(err, sql.ErrNoRows) {
		notFoundPartner(c)
		return
	}
	if err != nil {
		adminFail(c, err)
		return
	}
	if old != in.Logo {
		dropUnusedImages(c, h.db, h.imageDir, old)
	}
	h.audit(ctx, u.ID, c, "partner.update", "partner:"+strconv.FormatInt(id, 10), map[string]any{"name": in.Name})
	c.Status(http.StatusNoContent)
}

func (h adminHandlers) deletePartner(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := partnerParam(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var logo string
	var badges int
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `
			SELECT logo, (SELECT count(*) FROM app.partner_badge WHERE partner_id = $1)
			  FROM app.partner WHERE id = $1 FOR UPDATE`, id).Scan(&logo, &badges); err != nil {
			return err
		}
		if badges > 0 {
			return nil
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM app.partner WHERE id = $1`, id)
		return err
	})
	if errors.Is(err, sql.ErrNoRows) {
		notFoundPartner(c)
		return
	}
	if err != nil {
		adminFail(c, err)
		return
	}
	if badges > 0 {
		writeError(c, http.StatusConflict, "has_badges", "核發過徽章的合作夥伴不能刪除。請改成不公開")
		return
	}
	dropUnusedImages(c, h.db, h.imageDir, logo)
	h.audit(ctx, u.ID, c, "partner.delete", "partner:"+strconv.FormatInt(id, 10), nil)
	c.Status(http.StatusNoContent)
}

func (h adminHandlers) uploadPartnerLogo(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := partnerParam(c)
	if !ok {
		return
	}
	if h.imageDir == "" {
		writeError(c, http.StatusServiceUnavailable, "images_disabled", "目前不能上傳圖片")
		return
	}
	data, ok := readAppImage(c.Request.Body)
	if !ok {
		writeError(c, http.StatusBadRequest, "invalid_image", "圖片要小於 2 MB")
		return
	}
	out, name, err := encodeAppImage(data, logoImage)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_image", "只能上傳 PNG、JPEG 或 WebP 圖片")
		return
	}
	if err := saveAppImage(h.imageDir, name, out); err != nil {
		adminFail(c, err)
		return
	}
	ctx := c.Request.Context()
	var old string
	err = db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `SELECT logo FROM app.partner WHERE id = $1 FOR UPDATE`, id).Scan(&old); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE app.partner SET logo = $2, updated_at = now() WHERE id = $1`, id, name)
		return err
	})
	if errors.Is(err, sql.ErrNoRows) {
		dropUnusedImages(c, h.db, h.imageDir, name)
		notFoundPartner(c)
		return
	}
	if err != nil {
		adminFail(c, err)
		return
	}
	if old != name {
		dropUnusedImages(c, h.db, h.imageDir, old)
	}
	h.audit(ctx, u.ID, c, "partner.logo", "partner:"+strconv.FormatInt(id, 10), nil)
	writeData(c, http.StatusOK, gin.H{"logo": name, "logo_url": logoURL(name)}, nil)
}

func newBadgeCode() (string, error) {
	b := make([]byte, 12)
	max := big.NewInt(int64(len(badgeAlphabet)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = badgeAlphabet[n.Int64()]
	}
	return string(b), nil
}

func isUniqueViolation(err error, constraint string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505" && (constraint == "" || pg.ConstraintName == constraint)
}

func (h adminHandlers) issueBadge(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := partnerParam(c)
	if !ok {
		return
	}
	var in struct {
		Kind string `json:"kind"`
	}
	if !bindJSON(c, &in) {
		return
	}
	if !slices.Contains(badgeKinds, in.Kind) {
		writeError(c, http.StatusBadRequest, "invalid_kind", "請選擇徽章種類")
		return
	}
	ctx := c.Request.Context()
	var code string
	var err error
	for range 5 {
		if code, err = newBadgeCode(); err != nil {
			break
		}
		err = db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO app.partner_badge (partner_id, code, kind) VALUES ($1, $2, $3)`, id, code, in.Kind)
			return err
		})
		if !isUniqueViolation(err, "partner_badge_code_key") {
			break
		}
	}
	var pg *pgconn.PgError
	switch {
	case isUniqueViolation(err, "partner_badge_active_kind"):
		writeError(c, http.StatusConflict, "already_issued", "這個合作夥伴已經有這種徽章")
		return
	case errors.As(err, &pg) && pg.Code == "23503":
		notFoundPartner(c)
		return
	case err != nil:
		adminFail(c, err)
		return
	}
	h.audit(ctx, u.ID, c, "partner.badge.issue", "partner:"+strconv.FormatInt(id, 10), map[string]any{"code": code, "kind": in.Kind})
	writeData(c, http.StatusCreated, gin.H{"code": code}, nil)
}

func (h adminHandlers) revokeBadge(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	code := strings.ToUpper(c.Param("code"))
	var in struct {
		Reason string `json:"reason"`
	}
	if !bindJSON(c, &in) {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if utf8.RuneCountInString(in.Reason) > 200 {
		writeError(c, http.StatusBadRequest, "invalid_reason", "原因最多 200 個字")
		return
	}
	ctx := c.Request.Context()
	var n int64
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE app.partner_badge SET revoked_at = now(), revoke_reason = $2
			 WHERE code = $1 AND revoked_at IS NULL`, code, in.Reason)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		return err
	})
	if err != nil {
		adminFail(c, err)
		return
	}
	if n == 0 {
		writeError(c, http.StatusNotFound, "not_found", "找不到有效的徽章")
		return
	}
	h.audit(ctx, u.ID, c, "partner.badge.revoke", "badge:"+code, map[string]any{"reason": in.Reason})
	c.Status(http.StatusNoContent)
}

func (h adminHandlers) addPartnerMember(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := partnerParam(c)
	if !ok {
		return
	}
	var in struct {
		UserID int64 `json:"user_id"`
	}
	if !bindJSON(c, &in) {
		return
	}
	ctx := c.Request.Context()
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO app.partner_member (partner_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, in.UserID)
		return err
	})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23503" {
		writeError(c, http.StatusNotFound, "not_found", "找不到這個合作夥伴或帳號")
		return
	}
	if err != nil {
		adminFail(c, err)
		return
	}
	h.audit(ctx, u.ID, c, "partner.member.add", "partner:"+strconv.FormatInt(id, 10), map[string]any{"user_id": in.UserID})
	c.Status(http.StatusNoContent)
}

func (h adminHandlers) removePartnerMember(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := partnerParam(c)
	if !ok {
		return
	}
	uid, err := strconv.ParseInt(c.Param("user"), 10, 64)
	if err != nil || uid <= 0 {
		writeError(c, http.StatusNotFound, "not_found", "找不到這個帳號")
		return
	}
	ctx := c.Request.Context()
	err = db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM app.partner_member WHERE partner_id = $1 AND user_id = $2`, id, uid)
		return err
	})
	if err != nil {
		adminFail(c, err)
		return
	}
	h.audit(ctx, u.ID, c, "partner.member.remove", "partner:"+strconv.FormatInt(id, 10), map[string]any{"user_id": uid})
	c.Status(http.StatusNoContent)
}

func (h meHandlers) myPartners(c *gin.Context) {
	u := h.user(c)
	var list []partnerRow
	err := h.asUser(c, func(tx *sql.Tx) error {
		var err error
		list, err = loadPartners(c, tx, "id IN (SELECT partner_id FROM app.partner_member WHERE user_id = $1)", u.ID)
		return err
	})
	if err != nil {
		meFail(c, err)
		return
	}
	for i := range list {
		list[i].Logo = ""
	}
	writeData(c, http.StatusOK, list, nil)
}

type partnerApplication struct {
	ID           int64      `json:"id"`
	UserID       int64      `json:"user_id,omitempty"`
	Applicant    string     `json:"applicant,omitempty"`
	OrgType      string     `json:"org_type"`
	Name         string     `json:"name"`
	URL          string     `json:"url"`
	Intro        string     `json:"intro"`
	ContactName  string     `json:"contact_name"`
	ContactTitle string     `json:"contact_title"`
	ContactPhone string     `json:"contact_phone"`
	Kind         string     `json:"kind"`
	Description  string     `json:"description"`
	Wants        string     `json:"wants"`
	Period       string     `json:"period"`
	StartMonth   string     `json:"start_month"`
	BadgeURL     string     `json:"badge_url"`
	Listed       bool       `json:"listed"`
	Status       string     `json:"status"`
	ReviewNote   string     `json:"review_note"`
	PartnerID    *int64     `json:"partner_id"`
	BadgeCode    string     `json:"badge_code"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
	ReviewedAt   *time.Time `json:"reviewed_at"`
}

const applicationColumns = `a.id, a.user_id, u.display_name, a.org_type, a.name, a.url, a.intro, a.contact_name,
	a.contact_title, a.contact_phone, a.kind, a.description, a.wants, a.period, a.start_month, a.badge_url, a.listed,
	a.status, a.review_note, a.partner_id, a.badge_code, a.created_at, a.updated_at, a.reviewed_at`

func scanApplications(rows *sql.Rows) ([]partnerApplication, error) {
	defer rows.Close()
	list := []partnerApplication{}
	for rows.Next() {
		var a partnerApplication
		if err := rows.Scan(&a.ID, &a.UserID, &a.Applicant, &a.OrgType, &a.Name, &a.URL, &a.Intro, &a.ContactName,
			&a.ContactTitle, &a.ContactPhone, &a.Kind, &a.Description, &a.Wants, &a.Period, &a.StartMonth, &a.BadgeURL,
			&a.Listed, &a.Status, &a.ReviewNote, &a.PartnerID, &a.BadgeCode, &a.CreatedAt, &a.UpdatedAt,
			&a.ReviewedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

var (
	orgTypes       = []string{"company", "nonprofit", "school", "community", "individual"}
	partnerPeriods = []string{"long", "term", "once"}
	phoneRe        = regexp.MustCompile(`^[0-9+()# -]{0,30}$`)
	monthRe        = regexp.MustCompile(`^([0-9]{4}-(0[1-9]|1[0-2]))?$`)
)

type applicationInput struct {
	OrgType      string `json:"org_type"`
	Name         string `json:"name"`
	URL          string `json:"url"`
	Intro        string `json:"intro"`
	ContactName  string `json:"contact_name"`
	ContactTitle string `json:"contact_title"`
	ContactPhone string `json:"contact_phone"`
	Kind         string `json:"kind"`
	Description  string `json:"description"`
	Wants        string `json:"wants"`
	Period       string `json:"period"`
	StartMonth   string `json:"start_month"`
	BadgeURL     string `json:"badge_url"`
	Listed       bool   `json:"listed"`
	Agreed       bool   `json:"agreed"`
}

func bindApplication(c *gin.Context) (applicationInput, bool) {
	var in applicationInput
	if !bindJSON(c, &in) {
		return in, false
	}
	for _, f := range []*string{&in.Name, &in.URL, &in.Intro, &in.ContactName, &in.ContactTitle, &in.ContactPhone,
		&in.Description, &in.Wants, &in.StartMonth, &in.BadgeURL} {
		*f = strings.TrimSpace(*f)
	}
	n := utf8.RuneCountInString
	fail := func(code, msg string) (applicationInput, bool) {
		writeError(c, http.StatusBadRequest, code, msg)
		return in, false
	}
	switch {
	case !slices.Contains(orgTypes, in.OrgType):
		return fail("invalid_org_type", "請選擇身分")
	case in.Name == "" || n(in.Name) > 60:
		return fail("invalid_name", "名稱要 1 到 60 個字")
	case !partnerURLRe.MatchString(in.URL):
		return fail("invalid_url", "網站要用 https:// 開頭")
	case in.Intro == "" || n(in.Intro) > 300:
		return fail("invalid_intro", "介紹要 1 到 300 個字")
	case in.ContactName == "" || n(in.ContactName) > 60:
		return fail("invalid_contact_name", "請填寫聯絡人姓名")
	case n(in.ContactTitle) > 60:
		return fail("invalid_contact_title", "職稱最多 60 個字")
	case !phoneRe.MatchString(in.ContactPhone):
		return fail("invalid_contact_phone", "電話只能有數字、空格和 + - ( ) #")
	case !slices.Contains(badgeKinds, in.Kind):
		return fail("invalid_kind", "請選擇合作類別")
	case in.Description == "" || n(in.Description) > 1000:
		return fail("invalid_description", "可以提供的內容要 1 到 1000 個字")
	case n(in.Wants) > 1000:
		return fail("invalid_wants", "希望得到的內容最多 1000 個字")
	case !slices.Contains(partnerPeriods, in.Period):
		return fail("invalid_period", "請選擇合作期間")
	case !monthRe.MatchString(in.StartMonth):
		return fail("invalid_start_month", "預計開始的月份格式不對")
	case in.BadgeURL != "" && !partnerURLRe.MatchString(in.BadgeURL):
		return fail("invalid_badge_url", "放徽章的網址要用 https:// 開頭")
	case !in.Agreed:
		return fail("not_agreed", "請先閱讀徽章使用規範")
	}
	return in, true
}

func (h meHandlers) myApplications(c *gin.Context) {
	u := h.user(c)
	var list []partnerApplication
	err := h.asUser(c, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(c.Request.Context(), `
			SELECT `+applicationColumns+`
			  FROM app.partner_application a JOIN app.users u ON u.id = a.user_id
			 WHERE a.user_id = $1 ORDER BY a.id DESC`, u.ID)
		if err != nil {
			return err
		}
		list, err = scanApplications(rows)
		return err
	})
	if err != nil {
		meFail(c, err)
		return
	}
	for i := range list {
		list[i].UserID, list[i].Applicant = 0, ""
	}
	writeData(c, http.StatusOK, list, nil)
}

func (h meHandlers) applyPartner(c *gin.Context) {
	u := h.user(c)
	in, ok := bindApplication(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var id int64
	err := h.asUser(c, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO app.partner_application (user_id, org_type, name, url, intro, contact_name, contact_title,
			       contact_phone, kind, description, wants, period, start_month, badge_url, listed)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15) RETURNING id`,
			u.ID, in.OrgType, in.Name, in.URL, in.Intro, in.ContactName, in.ContactTitle, in.ContactPhone, in.Kind,
			in.Description, in.Wants, in.Period, in.StartMonth, in.BadgeURL, in.Listed).Scan(&id); err != nil {
			return err
		}
		return auth.AuditTx(ctx, tx, &u.ID, "partner.apply", "partner_application:"+strconv.FormatInt(id, 10), nil, c.ClientIP())
	})
	if isUniqueViolation(err, "partner_application_one_pending") {
		writeError(c, http.StatusConflict, "already_pending", "你已經有一份審核中的申請")
		return
	}
	if err != nil {
		meFail(c, err)
		return
	}
	writeData(c, http.StatusCreated, gin.H{"id": id}, nil)
}

func (h meHandlers) updateApplication(c *gin.Context) {
	u := h.user(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusNotFound, "not_found", "找不到這份申請")
		return
	}
	in, ok := bindApplication(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	var n int64
	err = h.asUser(c, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `
			UPDATE app.partner_application
			   SET org_type = $3, name = $4, url = $5, intro = $6, contact_name = $7, contact_title = $8,
			       contact_phone = $9, kind = $10, description = $11, wants = $12, period = $13, start_month = $14,
			       badge_url = $15, listed = $16, status = 'pending', updated_at = now()
			 WHERE id = $1 AND user_id = $2 AND status IN ('pending', 'needs_info')`,
			id, u.ID, in.OrgType, in.Name, in.URL, in.Intro, in.ContactName, in.ContactTitle, in.ContactPhone,
			in.Kind, in.Description, in.Wants, in.Period, in.StartMonth, in.BadgeURL, in.Listed)
		if err != nil {
			return err
		}
		if n, err = res.RowsAffected(); err != nil || n == 0 {
			return err
		}
		return auth.AuditTx(ctx, tx, &u.ID, "partner.apply.update", "partner_application:"+strconv.FormatInt(id, 10), nil, c.ClientIP())
	})
	if err != nil {
		meFail(c, err)
		return
	}
	if n == 0 {
		writeError(c, http.StatusNotFound, "not_found", "找不到可以修改的申請")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h meHandlers) withdrawApplication(c *gin.Context) {
	u := h.user(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusNotFound, "not_found", "找不到這份申請")
		return
	}
	var n int64
	err = h.asUser(c, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(c.Request.Context(), `
			UPDATE app.partner_application SET status = 'withdrawn'
			 WHERE id = $1 AND user_id = $2 AND status IN ('pending', 'needs_info')`, id, u.ID)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		return err
	})
	if err != nil {
		meFail(c, err)
		return
	}
	if n == 0 {
		writeError(c, http.StatusNotFound, "not_found", "找不到審核中的申請")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h adminHandlers) partnerApplications(c *gin.Context) {
	if _, ok := mustAdmin(c); !ok {
		return
	}
	var list []partnerApplication
	err := db.AsSystem(c.Request.Context(), h.db, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(c.Request.Context(), `
			SELECT `+applicationColumns+`
			  FROM app.partner_application a JOIN app.users u ON u.id = a.user_id
			 ORDER BY a.status NOT IN ('pending', 'needs_info'), a.id DESC LIMIT 200`)
		if err != nil {
			return err
		}
		list, err = scanApplications(rows)
		return err
	})
	if err != nil {
		adminFail(c, err)
		return
	}
	writeData(c, http.StatusOK, list, nil)
}

func applicationParam(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(c, http.StatusNotFound, "not_found", "找不到這份申請")
		return 0, false
	}
	return id, true
}

var errNotPending = errors.New("application is not pending")

func (h adminHandlers) approveApplication(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := applicationParam(c)
	if !ok {
		return
	}
	var in struct {
		PartnerID   int64  `json:"partner_id"`
		Group       string `json:"group"`
		Description string `json:"description"`
		Note        string `json:"note"`
	}
	if !bindJSON(c, &in) {
		return
	}
	in.Description, in.Note = strings.TrimSpace(in.Description), strings.TrimSpace(in.Note)
	if in.PartnerID == 0 {
		switch {
		case !slices.Contains(partnerGroups, in.Group):
			writeError(c, http.StatusBadRequest, "invalid_group", "請選擇分類")
			return
		case utf8.RuneCountInString(in.Description) > 120:
			writeError(c, http.StatusBadRequest, "invalid_description", "說明最多 120 個字")
			return
		}
	}
	if utf8.RuneCountInString(in.Note) > 500 {
		writeError(c, http.StatusBadRequest, "invalid_note", "備註最多 500 個字")
		return
	}
	ctx := c.Request.Context()
	var code string
	pid := in.PartnerID
	var a partnerApplication
	var partnerName string
	existing := false
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `
			SELECT user_id, name, url, kind, listed, status FROM app.partner_application WHERE id = $1 FOR UPDATE`, id).
			Scan(&a.UserID, &a.Name, &a.URL, &a.Kind, &a.Listed, &a.Status); err != nil {
			return err
		}
		if a.Status != "pending" && a.Status != "needs_info" {
			return errNotPending
		}
		if pid == 0 {
			if err := tx.QueryRowContext(ctx, `
				INSERT INTO app.partner (name, grp, description, url, sort, listed)
				VALUES ($1, $2, $3, $4, 100, $5) RETURNING id`, a.Name, in.Group, in.Description, a.URL, a.Listed).Scan(&pid); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO app.partner_member (partner_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, pid, a.UserID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `SAVEPOINT badge`); err != nil {
			return err
		}
		for range 5 {
			var err error
			if code, err = newBadgeCode(); err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO app.partner_badge (partner_id, code, kind) VALUES ($1, $2, $3)`, pid, code, a.Kind)
			if err == nil {
				break
			}
			if _, rerr := tx.ExecContext(ctx, `ROLLBACK TO SAVEPOINT badge`); rerr != nil {
				return rerr
			}
			if isUniqueViolation(err, "partner_badge_active_kind") {
				existing = true
				if err := tx.QueryRowContext(ctx, `
					SELECT code FROM app.partner_badge WHERE partner_id = $1 AND kind = $2 AND revoked_at IS NULL`,
					pid, a.Kind).Scan(&code); err != nil {
					return err
				}
				break
			}
			if !isUniqueViolation(err, "partner_badge_code_key") {
				return err
			}
		}
		if err := tx.QueryRowContext(ctx, `SELECT name FROM app.partner WHERE id = $1`, pid).Scan(&partnerName); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			UPDATE app.partner_application
			   SET status = 'approved', review_note = $2, partner_id = $3, badge_code = $4, reviewed_at = now()
			 WHERE id = $1`, id, in.Note, pid, code)
		return err
	})
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, sql.ErrNoRows):
		writeError(c, http.StatusNotFound, "not_found", "找不到這份申請")
		return
	case errors.Is(err, errNotPending):
		writeError(c, http.StatusConflict, "not_pending", "這份申請已經審核過了")
		return
	case errors.As(err, &pg) && pg.Code == "23503":
		notFoundPartner(c)
		return
	case err != nil:
		adminFail(c, err)
		return
	}
	h.audit(ctx, u.ID, c, "partner.application.approve", "partner_application:"+strconv.FormatInt(id, 10),
		map[string]any{"partner_id": pid, "code": code})
	h.notify.PartnerApproved(a.UserID, partnerName, badgeKindName[a.Kind], code, in.Note)
	writeData(c, http.StatusOK, gin.H{"partner_id": pid, "code": code, "existing": existing}, nil)
}

func (h adminHandlers) rejectApplication(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := applicationParam(c)
	if !ok {
		return
	}
	var in struct {
		Note string `json:"note"`
	}
	if !bindJSON(c, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	switch n := utf8.RuneCountInString(in.Note); {
	case n == 0:
		writeError(c, http.StatusBadRequest, "invalid_note", "請填寫不通過的原因")
		return
	case n > 500:
		writeError(c, http.StatusBadRequest, "invalid_note", "原因最多 500 個字")
		return
	}
	ctx := c.Request.Context()
	var userID int64
	var name string
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `
			UPDATE app.partner_application SET status = 'rejected', review_note = $2, reviewed_at = now()
			 WHERE id = $1 AND status IN ('pending', 'needs_info')
			RETURNING user_id, name`, id, in.Note).Scan(&userID, &name)
	})
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusConflict, "not_pending", "找不到審核中的申請")
		return
	}
	if err != nil {
		adminFail(c, err)
		return
	}
	h.audit(ctx, u.ID, c, "partner.application.reject", "partner_application:"+strconv.FormatInt(id, 10), nil)
	h.notify.PartnerRejected(userID, name, in.Note)
	c.Status(http.StatusNoContent)
}

func (h adminHandlers) requestApplicationInfo(c *gin.Context) {
	u, ok := mustAdmin(c)
	if !ok {
		return
	}
	id, ok := applicationParam(c)
	if !ok {
		return
	}
	var in struct {
		Note string `json:"note"`
	}
	if !bindJSON(c, &in) {
		return
	}
	in.Note = strings.TrimSpace(in.Note)
	switch n := utf8.RuneCountInString(in.Note); {
	case n == 0:
		writeError(c, http.StatusBadRequest, "invalid_note", "請填寫要補充的內容")
		return
	case n > 500:
		writeError(c, http.StatusBadRequest, "invalid_note", "內容最多 500 個字")
		return
	}
	ctx := c.Request.Context()
	var userID int64
	var name string
	err := db.AsSystem(ctx, h.db, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `
			UPDATE app.partner_application SET status = 'needs_info', review_note = $2, reviewed_at = now()
			 WHERE id = $1 AND status = 'pending'
			RETURNING user_id, name`, id, in.Note).Scan(&userID, &name)
	})
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusConflict, "not_pending", "找不到審核中的申請")
		return
	}
	if err != nil {
		adminFail(c, err)
		return
	}
	h.audit(ctx, u.ID, c, "partner.application.request_info", "partner_application:"+strconv.FormatInt(id, 10), nil)
	h.notify.PartnerNeedsInfo(userID, name, in.Note)
	c.Status(http.StatusNoContent)
}
