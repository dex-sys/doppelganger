package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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

	if len(results) == 0 {
		fmt.Println("  No results to analyze.")
		return
	}

	clusters := make(map[signature][]int)
	var order []signature
	for _, r := range results {
		s := signature{r.StatusCode, r.Size, r.BodyHash}
		if _, ok := clusters[s]; !ok {
			order = append(order, s)
		}
		clusters[s] = append(clusters[s], r.ID)
	}

	if len(clusters) == 1 {
		fmt.Printf("  All %d responses are identical (1 signature). No outlier detected.\n", len(results))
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

	fmt.Printf("  %d distinct response signatures over %d responses.\n", len(clusters), len(results))

	// Only call out winners when there is a clear majority baseline; otherwise
	// the responses are too heterogeneous to single one out confidently.
	if maxLen <= len(results)/2 {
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
