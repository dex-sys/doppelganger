package tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"doppelganger/config"
	"doppelganger/internal/engine"
)

func TestCollision(t *testing.T) {
	var count int32
	// Mock server that returns the SAME token for the first 2 requests
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current := atomic.AddInt32(&count, 1)

		token := "unique-token" // Default collision
		if current > 2 {
			token = fmt.Sprintf("token-%d", current)
		}

		w.WriteHeader(200)
		fmt.Fprintf(w, "Body with token: %s", token)
	}))
	defer ts.Close()

	// 3 threads. 1 & 2 should collide. 3 should be unique.
	cfg := &config.Config{
		Method:     "GET",
		URL:        ts.URL,
		Threads:    3,
		Grep:       "token: (.*)",
		Verbose:    true,
		AttackType: "flood",
	}

	results := engine.RunFlood(cfg) // This returns []Result

	engine.Analyze(results, cfg) // This calls CheckCollisions

	// Manually verify results have extracted values
	collidingCount := 0
	for _, r := range results {
		if r.Extracted == "unique-token" {
			collidingCount++
		}
	}

	if collidingCount != 2 {
		t.Errorf("Expected 2 colliding tokens, got %d", collidingCount)
	}
}
