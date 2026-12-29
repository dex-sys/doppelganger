package requester

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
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

// templateRe matches a single {{...}} placeholder (no nested braces).
var templateRe = regexp.MustCompile(`\{\{[^{}]+\}\}`)

// randomInt returns a token's value for {{random_int:MIN:MAX}} (inclusive).
// On a malformed spec it returns the original token unchanged.
func randomInt(token, inner string) string {
	parts := strings.Split(inner, ":") // ["random_int", MIN, MAX]
	if len(parts) != 3 {
		return token
	}
	min, err1 := strconv.Atoi(strings.TrimSpace(parts[1]))
	max, err2 := strconv.Atoi(strings.TrimSpace(parts[2]))
	if err1 != nil || err2 != nil || min > max {
		return token
	}
	return strconv.Itoa(min + rand.Intn(max-min+1))
}

// ApplyTemplate replaces placeholders in the content with dynamic values.
// Each occurrence is replaced independently, so repeated placeholders yield
// distinct values. Unknown or malformed placeholders are left untouched.
//
// Supported:
//   - {{uuid}}             pseudo UUID v4
//   - {{int}}              random int in [0, 100000)
//   - {{random}}           random 8-char alphanumeric string
//   - {{ts}}, {{timestamp}}  current Unix timestamp (seconds)
//   - {{random_int:MIN:MAX}} random int in [MIN, MAX] (inclusive)
func ApplyTemplate(content string) string {
	if content == "" {
		return ""
	}

	return templateRe.ReplaceAllStringFunc(content, func(token string) string {
		inner := token[2 : len(token)-2] // strip surrounding {{ }}
		switch {
		case inner == "uuid":
			return pseudoUUID()
		case inner == "int":
			return strconv.Itoa(rand.Intn(100000))
		case inner == "random":
			return randomString(8)
		case inner == "ts", inner == "timestamp":
			return strconv.FormatInt(time.Now().Unix(), 10)
		case strings.HasPrefix(inner, "random_int:"):
			return randomInt(token, inner)
		default:
			return token // unknown placeholder: leave as-is
		}
	})
}
