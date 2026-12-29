package tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"doppelganger/config"
	"doppelganger/internal/engine"
)

// TestLastByteLatencyMeasuresResponse verifies that RunLastByte's Duration
// captures server processing time (fire -> response), not just the final
// write syscall. Regression test for #17.
func TestLastByteLatencyMeasuresResponse(t *testing.T) {
	const delay = 120 * time.Millisecond

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	}))
	defer ts.Close()

	cfg := &config.Config{
		Method:     "GET",
		URL:        ts.URL,
		Threads:    1,
		AttackType: "lastbyte",
		Timeout:    5,
		Repeat:     1,
	}

	results := engine.RunLastByte(cfg)
	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}

	// Duration must include the server delay; allow margin for scheduling.
	if results[0].Duration < delay-30*time.Millisecond {
		t.Errorf("Duration %v does not reflect the server delay of %v (timing likely only the write)", results[0].Duration, delay)
	}
}
