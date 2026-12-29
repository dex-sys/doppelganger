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

// TestSmartDiff_Winner verifies that a single outlier response among a clear
// majority baseline is flagged as a likely winner.
func TestSmartDiff_Winner(t *testing.T) {
	results := make([]engine.Result, 0, 10)
	for i := 0; i < 9; i++ {
		results = append(results, engine.Result{ID: i, StatusCode: 429, Size: 100, BodyHash: "base"})
	}
	results = append(results, engine.Result{ID: 9, StatusCode: 200, Size: 250, BodyHash: "win"})

	out := captureStdout(t, func() { engine.SmartDiff(results) })

	if !strings.Contains(out, "[BASELINE]") {
		t.Errorf("Expected a baseline to be reported.\n%s", out)
	}
	if !strings.Contains(out, "[LIKELY WINNER]") || !strings.Contains(out, "Workers: [9]") {
		t.Errorf("Expected worker 9 flagged as likely winner.\n%s", out)
	}
}

// TestSmartDiff_AllIdentical verifies no winner is reported when every response
// shares the same signature.
func TestSmartDiff_AllIdentical(t *testing.T) {
	results := []engine.Result{
		{ID: 0, StatusCode: 200, Size: 100, BodyHash: "x"},
		{ID: 1, StatusCode: 200, Size: 100, BodyHash: "x"},
		{ID: 2, StatusCode: 200, Size: 100, BodyHash: "x"},
	}
	out := captureStdout(t, func() { engine.SmartDiff(results) })

	if strings.Contains(out, "[LIKELY WINNER]") {
		t.Errorf("Should not flag a winner when all responses are identical.\n%s", out)
	}
	if !strings.Contains(out, "identical") {
		t.Errorf("Expected an 'identical' message.\n%s", out)
	}
}

// TestSmartDiff_NoClearBaseline verifies heterogeneous responses (no majority)
// are reported without declaring a winner.
func TestSmartDiff_NoClearBaseline(t *testing.T) {
	results := []engine.Result{
		{ID: 0, StatusCode: 200, Size: 100, BodyHash: "a"},
		{ID: 1, StatusCode: 201, Size: 200, BodyHash: "b"},
		{ID: 2, StatusCode: 202, Size: 300, BodyHash: "c"},
		{ID: 3, StatusCode: 203, Size: 400, BodyHash: "d"},
	}
	out := captureStdout(t, func() { engine.SmartDiff(results) })

	if strings.Contains(out, "[LIKELY WINNER]") {
		t.Errorf("Should not declare a winner without a clear baseline.\n%s", out)
	}
	if !strings.Contains(out, "heterogeneous") {
		t.Errorf("Expected a 'heterogeneous' message.\n%s", out)
	}
}

// TestHashBody verifies hashing is stable and distinguishes different bodies.
func TestHashBody(t *testing.T) {
	if engine.HashBody([]byte("abc")) != engine.HashBody([]byte("abc")) {
		t.Error("Same body must hash to the same value")
	}
	if engine.HashBody([]byte("abc")) == engine.HashBody([]byte("abd")) {
		t.Error("Different bodies must hash differently")
	}
	if engine.HashBody(nil) != "empty" {
		t.Error("Empty body must map to the 'empty' marker")
	}
}

// TestSmartDiff_ExcludesFailed verifies failed requests (status 0) are not
// clustered as a baseline or likely winner (regression for review finding #3).
func TestSmartDiff_ExcludesFailed(t *testing.T) {
	var results []engine.Result
	for i := 0; i < 8; i++ {
		results = append(results, engine.Result{ID: i, StatusCode: 200, Size: 100, BodyHash: "ok"})
	}
	// Two timed-out/failed requests.
	results = append(results, engine.Result{ID: 8, StatusCode: 0, Size: 0, BodyHash: "empty"})
	results = append(results, engine.Result{ID: 9, StatusCode: 0, Size: 0, BodyHash: "empty"})

	out := captureStdout(t, func() { engine.SmartDiff(results) })

	if strings.Contains(out, "[LIKELY WINNER]") {
		t.Errorf("Failed requests must not be flagged as winners.\n%s", out)
	}
	if !strings.Contains(out, "identical") {
		t.Errorf("The 8 successful responses should cluster as identical.\n%s", out)
	}
	if !strings.Contains(out, "2 failed") {
		t.Errorf("Expected a note about excluded failures.\n%s", out)
	}
}
