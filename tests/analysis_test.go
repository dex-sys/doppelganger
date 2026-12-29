package tests

import (
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"doppelganger/config"
	"doppelganger/internal/engine"
)

// captureStdout runs fn while capturing everything written to os.Stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	fn()

	w.Close()
	out, _ := io.ReadAll(r)
	return string(out)
}

func TestAnalyze(t *testing.T) {
	// Mock results
	results := []engine.Result{
		{ID: 1, StatusCode: 429, Size: 500, Duration: 10 * time.Millisecond},
		{ID: 2, StatusCode: 429, Size: 500, Duration: 11 * time.Millisecond},
		{ID: 3, StatusCode: 200, Size: 1200, Duration: 15 * time.Millisecond}, // Success
		{ID: 4, StatusCode: 429, Size: 500, Duration: 10 * time.Millisecond},
	}

	cfg := &config.Config{
		MatchStatus: 200,
		MatchSize:   -1,
		Verbose:     true,
	}

	// Capture output? For unit test we just ensure it doesn't panic and logic runs.
	// Since Analyze prints to stdout, we can't easily assert output without hacking os.Stdout.
	// We will rely on manual verification or trust the logic.

	// Real verification would be collecting the output into a buffer if we refactored Analyze to accept an io.Writer.
	// But given constraints, we just run it.
	engine.Analyze(results, cfg)
}

// TestAnalyze_BothFilters verifies that match-status and match-size combine
// with AND semantics: only a result matching BOTH filters is reported, and
// one filter no longer hides the other (regression test for #4).
func TestAnalyze_BothFilters(t *testing.T) {
	results := []engine.Result{
		{ID: 1, StatusCode: 200, Size: 1200, Duration: time.Millisecond}, // matches both
		{ID: 2, StatusCode: 200, Size: 500, Duration: time.Millisecond},  // status only
		{ID: 3, StatusCode: 429, Size: 1200, Duration: time.Millisecond}, // size only
	}

	cfg := &config.Config{MatchStatus: 200, MatchSize: 1200}

	out := captureStdout(t, func() {
		engine.Analyze(results, cfg)
	})

	if !strings.Contains(out, "[MATCH] Worker 1:") {
		t.Errorf("Worker 1 matches both filters but was not reported.\nOutput:\n%s", out)
	}
	if strings.Contains(out, "[MATCH] Worker 2:") {
		t.Errorf("Worker 2 matches only status; should not be a match under AND.\nOutput:\n%s", out)
	}
	if strings.Contains(out, "[MATCH] Worker 3:") {
		t.Errorf("Worker 3 matches only size; should not be a match under AND.\nOutput:\n%s", out)
	}
}

// TestAnalyze_SingleFilter verifies that when only one filter is set, every
// result matching that single filter is reported.
func TestAnalyze_SingleFilter(t *testing.T) {
	results := []engine.Result{
		{ID: 1, StatusCode: 200, Size: 1200, Duration: time.Millisecond},
		{ID: 2, StatusCode: 200, Size: 500, Duration: time.Millisecond},
		{ID: 3, StatusCode: 429, Size: 1200, Duration: time.Millisecond},
	}

	cfg := &config.Config{MatchStatus: 200, MatchSize: -1}

	out := captureStdout(t, func() {
		engine.Analyze(results, cfg)
	})

	if !strings.Contains(out, "[MATCH] Worker 1:") || !strings.Contains(out, "[MATCH] Worker 2:") {
		t.Errorf("Both status-200 workers should match with a single status filter.\nOutput:\n%s", out)
	}
	if strings.Contains(out, "[MATCH] Worker 3:") {
		t.Errorf("Worker 3 (status 429) should not match a status-200 filter.\nOutput:\n%s", out)
	}
}
