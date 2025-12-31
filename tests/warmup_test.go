package tests

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"doppelganger/config"
	"doppelganger/internal/engine"
)

func TestWarmUp(t *testing.T) {
	var count int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&count, 1)
		w.WriteHeader(200)
	}))
	defer ts.Close()

	// 1 thread, 1 repeat, WarmUp = true (5 requests)
	// Total expected: 5 (warmup) + 1 (attack) = 6
	cfg := &config.Config{
		Method:     "GET",
		URL:        ts.URL,
		Threads:    1,
		Repeat:     1,
		WarmUp:     true,
		Verbose:    true,
		AttackType: "flood",
	}

	engine.Start(cfg)

	got := atomic.LoadInt32(&count)
	if got != 6 {
		t.Errorf("Expected 6 requests (5 warmup + 1 attack), got %d", got)
	}
}
