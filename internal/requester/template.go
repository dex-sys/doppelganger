package requester

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// Note: since Go 1.20 the top-level math/rand source is auto-seeded, so no
// explicit rand.Seed is needed. Values here are not cryptographically secure;
// they are only for request uniqueness/fuzzing.

// randomString generates a random alphanumeric string of length n.
func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

// pseudoUUID generates a pseudo-v4 UUID (not crypto secure, sufficient for fuzzing).
func pseudoUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40 // Version 4
	b[8] = (b[8] & 0x3f) | 0x80 // Variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// ApplyTemplate replaces placeholders in the content with dynamic values.
// Supported: {{uuid}}, {{int}}, {{random}}, {{ts}}
func ApplyTemplate(content string) string {
	if content == "" {
		return ""
	}

	keys := []string{"{{uuid}}", "{{int}}", "{{random}}", "{{ts}}"}

	result := content

	for _, key := range keys {
		for strings.Contains(result, key) {
			var replacement string
			switch key {
			case "{{uuid}}":
				replacement = pseudoUUID()
			case "{{int}}":
				replacement = fmt.Sprintf("%d", rand.Intn(100000))
			case "{{random}}":
				replacement = randomString(8)
			case "{{ts}}":
				replacement = fmt.Sprintf("%d", time.Now().Unix())
			}
			// Replace only the first occurrence to ensure uniqueness for next loop
			result = strings.Replace(result, key, replacement, 1)
		}
	}

	return result
}
