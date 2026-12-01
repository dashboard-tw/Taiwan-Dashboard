// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package api

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"log/slog"
	"net/http"
	"regexp"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// 頁尾的瀏覽人次與在線人數。
// 瀏覽人次：瀏覽器每次開啟網站送一次 new=true，存在資料庫，永久累計。
// 在線人數：開著的網頁每 2 分鐘回報一次，5 分鐘內有回報的算在線，只放在記憶體。
// 訪客代碼是瀏覽器產生的隨機字串。IP 只以加鹽雜湊暫存在記憶體，用來限制灌數字，不寫入資料庫，也不記錄看了哪些頁面。

const (
	onlineWindow   = 5 * time.Minute
	sweepEvery     = 30 * time.Second
	maxVisitors    = 50000
	visitorsPerIP  = 20
	newVisitsPerIP = 30
)

var visitorIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{8,40}$`)

type visitor struct {
	at time.Time
	ip string
}

type presence struct {
	db       *sql.DB
	now      func() time.Time
	mu       sync.Mutex
	seen     map[string]visitor
	perIP    map[string]int
	newByIP  map[string]int
	swept    time.Time
	newReset time.Time
	salt     []byte
}

func newPresence(db *sql.DB) *presence {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	return &presence{db: db, now: time.Now, salt: salt}
}

func (p *presence) ipKey(ip string) string {
	sum := sha256.Sum256(append(append([]byte{}, p.salt...), ip...))
	return hex.EncodeToString(sum[:8])
}

func (p *presence) touch(id, ip string, isNew bool) (online int, count bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	now := p.now()
	if p.seen == nil {
		p.seen, p.perIP, p.newByIP = map[string]visitor{}, map[string]int{}, map[string]int{}
	}
	if now.Sub(p.swept) >= sweepEvery {
		for k, v := range p.seen {
			if now.Sub(v.at) > onlineWindow {
				delete(p.seen, k)
				if p.perIP[v.ip] <= 1 {
					delete(p.perIP, v.ip)
				} else {
					p.perIP[v.ip]--
				}
			}
		}
		p.swept = now
	}
	if now.Sub(p.newReset) >= time.Hour {
		p.newByIP = map[string]int{}
		p.newReset = now
	}
	v, known := p.seen[id]
	switch {
	case known:
		ip = v.ip
	case len(p.seen) >= maxVisitors || p.perIP[ip] >= visitorsPerIP:
		return len(p.seen), false
	default:
		p.perIP[ip]++
	}
	p.seen[id] = visitor{at: now, ip: ip}
	// 同一個代碼在線時重送 new 不重複計算
	count = isNew && !known && p.newByIP[ip] < newVisitsPerIP
	if count {
		p.newByIP[ip]++
	}
	return len(p.seen), count
}

func (p *presence) handle(c *gin.Context) {
	var in struct {
		ID  string `json:"id"`
		New bool   `json:"new"`
	}
	if !bindJSON(c, &in) {
		return
	}
	if !visitorIDRe.MatchString(in.ID) {
		writeError(c, http.StatusBadRequest, "invalid_id", "訪客代碼格式不正確")
		return
	}
	online, count := p.touch(in.ID, p.ipKey(c.ClientIP()), in.New)
	ctx := c.Request.Context()
	if count {
		if _, err := p.db.ExecContext(ctx, `
			INSERT INTO app.site_visit_daily AS v (day, visits) VALUES ((now() AT TIME ZONE 'Asia/Taipei')::date, 1)
			ON CONFLICT (day) DO UPDATE SET visits = v.visits + 1`); err != nil {
			slog.Error("count site visit", "error", err)
		}
	}
	var visits int64
	if err := p.db.QueryRowContext(ctx, `SELECT coalesce(sum(visits), 0) FROM app.site_visit_daily`).Scan(&visits); err != nil {
		slog.Error("read site visits", "error", err)
	}
	noStore(c)
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"visits": visits, "online": online}})
}
