package tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"doppelganger/config"
	"doppelganger/internal/engine"
)

func TestRepeater(t *testing.T) {
	var count int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&count, 1)
		w.WriteHeader(200)
	}))
	defer ts.Close()

	// 2 repeats, 2 threads = 4 total requests
	cfg := &config.Config{
		Method:     "GET",
		URL:        ts.URL,
		Threads:    2,
		Repeat:     2,
		Delay:      100, // 100ms delay
		Verbose:    false,
		AttackType: "flood",
	}

	start := time.Now()
	engine.Start(cfg)
	duration := time.Since(start)

	if atomic.LoadInt32(&count) != 4 {
		t.Errorf("Expected 4 requests, got %d", count)
	}

	// Check delay (should be at least 100ms)
	if duration < 100*time.Millisecond {
		t.Errorf("Execution too fast (%v), delay likely ignored", duration)
	}

	fmt.Printf("Repeater test took %v\n", duration)
}
