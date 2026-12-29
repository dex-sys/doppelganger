package tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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

// TestTimeBasedAnalysis_Outlier verifies a clearly slow response is flagged.
func TestTimeBasedAnalysis_Outlier(t *testing.T) {
	var results []engine.Result
	for i := 0; i < 9; i++ {
		results = append(results, engine.Result{ID: i, StatusCode: 200, Duration: 10 * time.Millisecond})
	}
	results = append(results, engine.Result{ID: 9, StatusCode: 200, Duration: 500 * time.Millisecond})

	out := captureStdout(t, func() { engine.TimeBasedAnalysis(results) })

	if !strings.Contains(out, "Worker 9:") {
		t.Errorf("Expected worker 9 flagged as a slow outlier.\n%s", out)
	}
}

// TestTimeBasedAnalysis_NoOutlier verifies uniform latencies yield no outliers.
func TestTimeBasedAnalysis_NoOutlier(t *testing.T) {
	var results []engine.Result
	for i := 0; i < 8; i++ {
		results = append(results, engine.Result{ID: i, StatusCode: 200, Duration: 10 * time.Millisecond})
	}
	out := captureStdout(t, func() { engine.TimeBasedAnalysis(results) })

	if !strings.Contains(out, "(none)") {
		t.Errorf("Expected no outliers for uniform latencies.\n%s", out)
	}
}

// TestTimeBasedAnalysis_FewSamples verifies graceful handling of too few samples.
func TestTimeBasedAnalysis_FewSamples(t *testing.T) {
	results := []engine.Result{{ID: 0, StatusCode: 200, Duration: 10 * time.Millisecond}}
	out := captureStdout(t, func() { engine.TimeBasedAnalysis(results) })
	if !strings.Contains(out, "Not enough") {
		t.Errorf("Expected 'Not enough' message.\n%s", out)
	}
}
