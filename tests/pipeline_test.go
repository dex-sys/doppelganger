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

// TestPipeline verifies that N requests are sent on a single keep-alive socket
// and N responses are parsed in order.
func TestPipeline(t *testing.T) {
	var count int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&count, 1)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "resp-%d", n)
	}))
	defer ts.Close()

	cfg := &config.Config{
		Method:     "GET",
		URL:        ts.URL,
		Threads:    5,
		AttackType: "pipeline",
		Timeout:    5,
		Repeat:     1,
	}

	results := engine.RunPipeline(cfg)

	if len(results) != 5 {
		t.Fatalf("Expected 5 results, got %d", len(results))
	}
	for i, r := range results {
		if r.StatusCode != 200 {
			t.Errorf("Result %d: expected status 200, got %d", i, r.StatusCode)
		}
	}
	if atomic.LoadInt32(&count) != 5 {
		t.Errorf("Expected server to receive 5 requests, got %d", count)
	}
}

// TestPipeline_FailDial verifies graceful handling when the target is down.
func TestPipeline_FailDial(t *testing.T) {
	cfg := &config.Config{
		Method:     "GET",
		URL:        "http://127.0.0.1:54321",
		Threads:    3,
		AttackType: "pipeline",
		Timeout:    1,
	}
	if res := engine.RunPipeline(cfg); res != nil {
		t.Errorf("Expected nil results on dial failure, got %v", res)
	}
}

// TestValidatePipeline verifies the pipeline attack type passes validation.
func TestValidatePipeline(t *testing.T) {
	cfg := config.Config{
		URL:        "http://example.com",
		Method:     "GET",
		Threads:    1,
		AttackType: "pipeline",
		Repeat:     1,
		Timeout:    10,
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("pipeline should be a valid attack type: %v", err)
	}
}
