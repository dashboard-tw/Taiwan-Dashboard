package mcpserver

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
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
