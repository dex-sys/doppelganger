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

func TestAttack(t *testing.T) {
	// Count concurrent requests approx
	var concurrentReqs int32
	var maxConcurrentReqs int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current := atomic.AddInt32(&concurrentReqs, 1)
		defer atomic.AddInt32(&concurrentReqs, -1)

		// Track max concurrency
		for {
			max := atomic.LoadInt32(&maxConcurrentReqs)
			if current <= max {
				break
			}
			if atomic.CompareAndSwapInt32(&maxConcurrentReqs, max, current) {
				break
			}
		}

		// Hold request a bit to ensure overlap
		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	}))
	defer ts.Close()

	cfg := &config.Config{
		Method:  "GET",
		URL:     ts.URL,
		Threads: 10,
		Verbose: true, // to test logs
		Repeat:  1,
	}

	engine.Start(cfg)

	// We can't strictly assert perfect concurrency with this simple test,
	// but we can check if it runs without panic and hits the server.
	if atomic.LoadInt32(&maxConcurrentReqs) == 0 {
		t.Error("Server was not hit")
	}
	// Note: maxConcurrentReqs might not be exactly 10 due to scheduling, but should be > 1
	t.Logf("Max concurrent requests detected: %d", atomic.LoadInt32(&maxConcurrentReqs))
}

func TestAttack_LastByte_FailDial(t *testing.T) {
	cfg := &config.Config{
		Method:     "GET",
		URL:        "http://127.0.0.1:54321", // Closed port
		Threads:    2,
		AttackType: "lastbyte",
		Repeat:     1,
		Verbose:    false,
		Timeout:    1,
	}
	results := engine.RunLastByte(cfg)
	if len(results) != cfg.Threads {
		t.Fatalf("Expected %d results, got %d", cfg.Threads, len(results))
	}
	for i, r := range results {
		if r.StatusCode != 0 {
			t.Errorf("Result %d: expected status 0 on dial failure, got %d", i, r.StatusCode)
		}
	}
}

func TestAttack_H2_FailDial(t *testing.T) {
	cfg := &config.Config{
		Method:     "GET",
		URL:        "http://127.0.0.1:54321", // Closed port
		Threads:    1,
		AttackType: "h2",
		Repeat:     1,
		Verbose:    false,
		Timeout:    1,
	}
	if res := engine.RunH2(cfg); res != nil {
		t.Errorf("Expected nil results on dial failure, got %v", res)
	}
}
