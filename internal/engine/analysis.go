package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"time"

	"doppelganger/config"
)

// Result holds the outcome of a single request.
type Result struct {
	ID         int
	StatusCode int
	Size       int
	Duration   time.Duration
	Extracted  string
	BodyHash   string
}

// HashBody returns a short, stable fingerprint of a response body. An empty
// body yields a fixed marker so identical empty responses cluster together.
func HashBody(body []byte) string {
	if len(body) == 0 {
		return "empty"
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:8]) // first 8 bytes is enough to distinguish
}

// Analyze processes the results and prints a summary.
func Analyze(results []Result, cfg *config.Config) {
	total := len(results)
	statusCounts := make(map[int]int)
	sizeCounts := make(map[int]int)

	fmt.Printf("\n--- Analysis Summary ---\n")
	fmt.Printf("Total Requests: %d\n", total)

	for _, r := range results {
		statusCounts[r.StatusCode]++
		sizeCounts[r.Size]++
	}

	fmt.Println("\n[Status Codes]")
	for code, count := range statusCounts {
		fmt.Printf("  %d: %d\n", code, count)
	}

	fmt.Println("\n[Response Sizes]")
	for size, count := range sizeCounts {
		fmt.Printf("  %d bytes: %d\n", size, count)
	}

	// Simple Heuristic for Success
	// Filter results if user provided a match criteria
	fmt.Println("\n--- Potential Successes ---")
	matchesFound := false
	statusSet := cfg.MatchStatus != -1
	sizeSet := cfg.MatchSize != -1
	for _, r := range results {
		// Each active filter must match (logical AND). A disabled filter
		// (-1) does not constrain the result. This lets both filters be
		// combined to isolate a single response instead of one hiding the other.
		statusOK := !statusSet || r.StatusCode == cfg.MatchStatus
		sizeOK := !sizeSet || r.Size == cfg.MatchSize
		if (statusSet || sizeSet) && statusOK && sizeOK {
			matchesFound = true
			fmt.Printf("  [MATCH] Worker %d: Status %d, Size %d, Duration %v\n", r.ID, r.StatusCode, r.Size, r.Duration)
		}

		if r.Extracted != "" {
			fmt.Printf("    Extracted: %s\n", r.Extracted)
		}
	}

	if !matchesFound && (cfg.MatchStatus != -1 || cfg.MatchSize != -1) {
		fmt.Println("  No requests matched the filters.")
	} else if cfg.MatchStatus == -1 && cfg.MatchSize == -1 {
		fmt.Println("  (No filters set. Use -match-status or -match-size to isolate hits)")
	}

	// Automatic success detection (smart diffing)
	if cfg.AutoDetect {
		SmartDiff(results)
	}

	// Time-based analysis (weak, supplementary signal)
	if cfg.TimeAnalysis {
		TimeBasedAnalysis(results)
	}

	// Check for Collisions if Grep was used
	if cfg.Grep != "" {
		CheckCollisions(results)
	}
}

// signature identifies a response "shape" for clustering.
type signature struct {
	status int
	size   int
	hash   string
}

// SmartDiff groups responses by (status, size, body hash) and, when there is a
// clear majority baseline, reports the minority responses as likely race
// winners. It is a heuristic: a differing response is a strong hint, not proof.
func SmartDiff(results []Result) {
	fmt.Println("\n--- Smart Diffing (Auto Detection) ---")

	// Only cluster successful responses: a failed/timed-out request (status 0)
	// or an H2 RST (999) is not a race outcome and must not become a baseline or
	// a "likely winner".
	var valid []Result
	excluded := 0
	for _, r := range results {
		if isFailedResult(r) {
			excluded++
			continue
		}
		valid = append(valid, r)
	}

	if len(valid) == 0 {
		fmt.Printf("  No successful responses to analyze (%d failed).\n", excluded)
		return
	}

	clusters := make(map[signature][]int)
	var order []signature
	for _, r := range valid {
		s := signature{r.StatusCode, r.Size, r.BodyHash}
		if _, ok := clusters[s]; !ok {
			order = append(order, s)
		}
		clusters[s] = append(clusters[s], r.ID)
	}

	if excluded > 0 {
		fmt.Printf("  (%d failed response(s) excluded.)\n", excluded)
	}

	if len(clusters) == 1 {
		fmt.Printf("  All %d successful responses are identical (1 signature). No outlier detected.\n", len(valid))
		return
	}

	// Baseline = the largest cluster.
	var baseline signature
	maxLen := -1
	for s, ids := range clusters {
		if len(ids) > maxLen {
			maxLen = len(ids)
			baseline = s
		}
	}

	fmt.Printf("  %d distinct response signatures over %d successful responses.\n", len(clusters), len(valid))

	// Only call out winners when there is a clear majority baseline; otherwise
	// the responses are too heterogeneous to single one out confidently.
	if maxLen <= len(valid)/2 {
		fmt.Println("  No clear baseline (responses are heterogeneous). Signatures:")
		sortSignatures(order, clusters)
		for _, s := range order {
			fmt.Printf("    %dx  Status %d, Size %d  Workers: %v\n", len(clusters[s]), s.status, s.size, clusters[s])
		}
		return
	}

	fmt.Printf("  [BASELINE] %dx  Status %d, Size %d\n", maxLen, baseline.status, baseline.size)
	for _, s := range order {
		if s == baseline {
			continue
		}
		ids := clusters[s]
		fmt.Printf("  [LIKELY WINNER] %dx  Status %d, Size %d  Workers: %v\n", len(ids), s.status, s.size, ids)
	}
}

// sortSignatures orders signatures by cluster size descending for stable output.
func sortSignatures(order []signature, clusters map[signature][]int) {
	sort.SliceStable(order, func(i, j int) bool {
		return len(clusters[order[i]]) > len(clusters[order[j]])
	})
}

// isFailedResult reports whether a result represents a failed request rather
// than a real server response (dial/read failure -> status 0, H2 RST -> 999).
func isFailedResult(r Result) bool {
	return r.StatusCode == 0 || r.StatusCode == 999
}

// percentile returns the p-th percentile (0-100) of a slice sorted ascending,
// linearly interpolating between ranks so small samples are not collapsed onto
// the minimum.
func percentile(sorted []time.Duration, p float64) time.Duration {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return sorted[0]
	}
	rank := p / 100 * float64(n-1)
	lo := int(math.Floor(rank))
	hi := int(math.Ceil(rank))
	if lo == hi {
		return sorted[lo]
	}
	frac := rank - float64(lo)
	return sorted[lo] + time.Duration(frac*float64(sorted[hi]-sorted[lo]))
}

// TimeBasedAnalysis reports latency statistics and flags slow outliers.
//
// This is a WEAK, supplementary heuristic. An elevated response time *can*
// indicate a request that held a database lock, but network jitter, TLS and OS
// scheduling usually dominate the signal, so outliers here are hints to
// investigate, never proof of a successful race. Prefer Smart Diffing, status
// and size signals as primary indicators.
func TimeBasedAnalysis(results []Result) {
	fmt.Println("\n--- Time-Based Analysis (heuristic) ---")

	// Only time successful responses: a timed-out request carries Duration≈Timeout
	// with status 0 and would both inflate the mean/σ (hiding the real winner) and
	// report itself as a slow outlier.
	var samples []Result
	for _, r := range results {
		if r.Duration > 0 && !isFailedResult(r) {
			samples = append(samples, r)
		}
	}

	if len(samples) < 2 {
		fmt.Println("  Not enough successful timing samples to analyze.")
		return
	}

	durations := make([]time.Duration, len(samples))
	var sum time.Duration
	for i, s := range samples {
		durations[i] = s.Duration
		sum += s.Duration
	}
	mean := sum / time.Duration(len(durations))

	sorted := append([]time.Duration(nil), durations...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	var variance float64
	for _, d := range durations {
		diff := float64(d - mean)
		variance += diff * diff
	}
	variance /= float64(len(durations))
	stddev := time.Duration(math.Sqrt(variance))

	fmt.Printf("  Samples: %d\n", len(durations))
	fmt.Printf("  min=%v  p50=%v  mean=%v  p95=%v  max=%v  stddev=%v\n",
		sorted[0], percentile(sorted, 50), mean, percentile(sorted, 95), sorted[len(sorted)-1], stddev)

	// Flag responses noticeably slower than the mean.
	threshold := mean + 2*stddev
	fmt.Println("  Outliers (> mean + 2σ) — WEAK signal, not proof:")
	found := false
	for _, s := range samples {
		if s.Duration > threshold {
			found = true
			fmt.Printf("    Worker %d: %v (mean %v, +%v over threshold)\n", s.ID, s.Duration, mean, s.Duration-threshold)
		}
	}
	if !found {
		fmt.Println("    (none)")
	}
}
