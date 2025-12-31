package engine

import (
	"fmt"
	"regexp"
)

// ExtractValue applies the regex to the body and returns the first group.
// Returns empty string if no match.
func ExtractValue(body []byte, pattern string) string {
	if pattern == "" {
		return ""
	}

	// Recompiling every time is inefficient but kept for simplicity as per previous robust impl
	re := regexp.MustCompile(pattern)
	matches := re.FindSubmatch(body)
	if len(matches) > 1 {
		return string(matches[1])
	}
	return ""
}

// CheckCollisions inspects the results for duplicate extracted values.
func CheckCollisions(results []Result) {
	fmt.Println("\n--- Collision Detection ---")

	seen := make(map[string][]int) // Value -> List of Worker IDs

	for _, r := range results {
		if r.Extracted != "" {
			seen[r.Extracted] = append(seen[r.Extracted], r.ID)
		}
	}

	collisionFound := false
	for val, ids := range seen {
		if len(ids) > 1 {
			collisionFound = true
			fmt.Printf("\n[CRITICAL] Collision Detected for value: '%s'\n", val)
			fmt.Printf("  -> Received by Workers: %v\n", ids)
		}
	}

	if !collisionFound {
		fmt.Println("No collisions detected.")
	}
}
