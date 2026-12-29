package engine

import (
	"doppelganger/config"
	"fmt"
	"time"
)

// Result holds the outcome of a single request.
type Result struct {
	ID         int
	StatusCode int
	Size       int
	Duration   time.Duration
	Extracted  string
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

	// Check for Collisions if Grep was used
	if cfg.Grep != "" {
		CheckCollisions(results)
	}
}
