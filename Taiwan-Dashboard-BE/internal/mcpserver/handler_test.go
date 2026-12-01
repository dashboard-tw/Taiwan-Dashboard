// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

package mcpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestPerUserStreamLimit(t *testing.T) {
	release := make(chan struct{})
	var started sync.WaitGroup
	h := perUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := r.Context().Deadline(); r.Method == http.MethodGet && !ok {
			t.Error("stream has no deadline")
		}
		started.Done()
		<-release
	}))

	var done sync.WaitGroup
	for range UserStreams {
		started.Add(1)
		done.Add(1)
		go func() {
			defer done.Done()
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/mcp/sse", nil))
		}()
	}
	started.Wait()

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/mcp/sse", nil))
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("extra stream: status %d, want 429", w.Code)
	}

	started.Add(1)
	post := make(chan int, 1)
	go func() {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/mcp", nil))
		post <- w.Code
	}()
	started.Wait()
	close(release)
	select {
	case code := <-post:
		if code != http.StatusOK {
			t.Fatalf("post while streams are open: status %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("post did not finish")
	}
	done.Wait()
}

func TestSafeHidesInternalErrors(t *testing.T) {
	h := safe(func(_ context.Context, _ *mcp.CallToolRequest, in string) (*mcp.CallToolResult, any, error) {
		if in == "db" {
			return nil, nil, errors.New(`pq: relation "data.secret" does not exist`)
		}
		return nil, nil, UserErrorf("dataset %s not found", in)
	})
	if _, _, err := h(context.Background(), nil, "db"); err == nil || strings.Contains(err.Error(), "relation") {
		t.Errorf("database error leaked: %v", err)
	}
	if _, _, err := h(context.Background(), nil, "x"); err == nil || err.Error() != "dataset x not found" {
		t.Errorf("user error changed: %v", err)
	}
}
