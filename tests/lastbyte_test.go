package tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"doppelganger/config"
	"doppelganger/internal/engine"
)

func TestAttackLastByte(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Just simple response
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	}))
	defer ts.Close()

	cfg := &config.Config{
		Method:     "GET",
		URL:        ts.URL,
		Threads:    5,
		Verbose:    true,
		AttackType: "lastbyte",
		Timeout:    2,
		Repeat:     1,
	}

	// This is checking for no panics and basic connectivity
	// Ideally we'd test that the last byte arrived late, but that's hard to test deterministically without a complex mock TCP server.
	engine.Start(cfg)
}
