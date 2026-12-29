package tests

import (
	"strconv"
	"strings"
	"testing"

	"doppelganger/internal/requester"
)

func TestApplyTemplate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains []string // Strings that should NOT appear or should appear
		// We can't verify exact output for random values easily.
		// So we check if the placeholder is gone and replaced by something valid.
	}{
		{"UUID", "User: {{uuid}}", []string{"-"}},
		{"Int", "ID: {{int}}", []string{}},
		{"Random", "Nonce: {{random}}", []string{}},
		{"Timestamp", "Time: {{ts}}", []string{}},
		{"TimestampAlias", "Time: {{timestamp}}", []string{}},
		{"RandomInt", "Qty: {{random_int:1:10}}", []string{}},
		{"Mixed", "{{random}}-{{int}}", []string{}},
		{"Multiple UUIDs", "{{uuid}} and {{uuid}}", []string{"-"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := requester.ApplyTemplate(tt.input)

			if strings.Contains(got, "{{") {
				t.Errorf("Result still contains placeholders: %s", got)
			}

			if tt.input != "" && got == "" {
				t.Errorf("Result became empty")
			}

			// For Multiple UUIDs, check if they are different (highly likely)
			if tt.name == "Multiple UUIDs" {
				parts := strings.Split(got, " and ")
				if len(parts) == 2 && parts[0] == parts[1] {
					t.Errorf("Expected unique values, got same: %s", parts[0])
				}
			}
		})
	}
}

// TestApplyTemplate_RandomIntRange verifies {{random_int:MIN:MAX}} stays within
// the inclusive range across many iterations.
func TestApplyTemplate_RandomIntRange(t *testing.T) {
	for i := 0; i < 200; i++ {
		got := requester.ApplyTemplate("{{random_int:5:8}}")
		n, err := strconv.Atoi(got)
		if err != nil {
			t.Fatalf("Expected an integer, got %q (err %v)", got, err)
		}
		if n < 5 || n > 8 {
			t.Fatalf("Value %d out of range [5,8]", n)
		}
	}
}

// TestApplyTemplate_RandomIntSingle verifies an inclusive single-value range.
func TestApplyTemplate_RandomIntSingle(t *testing.T) {
	if got := requester.ApplyTemplate("{{random_int:7:7}}"); got != "7" {
		t.Errorf("Expected 7, got %q", got)
	}
}

// TestApplyTemplate_Malformed verifies malformed/unknown placeholders are left
// untouched instead of producing garbage.
func TestApplyTemplate_Malformed(t *testing.T) {
	cases := []string{
		"{{random_int:10:1}}",  // min > max
		"{{random_int:a:b}}",   // non-numeric
		"{{random_int:1}}",     // missing max
		"{{random_int:1:2:3}}", // too many parts
		"{{unknown_placeholder}}",
	}
	for _, in := range cases {
		if got := requester.ApplyTemplate(in); got != in {
			t.Errorf("Expected malformed placeholder %q to be left as-is, got %q", in, got)
		}
	}
}

// TestApplyTemplate_TimestampAlias verifies {{ts}} and {{timestamp}} both yield
// a numeric Unix timestamp.
func TestApplyTemplate_TimestampAlias(t *testing.T) {
	for _, in := range []string{"{{ts}}", "{{timestamp}}"} {
		got := requester.ApplyTemplate(in)
		if _, err := strconv.ParseInt(got, 10, 64); err != nil {
			t.Errorf("Expected numeric timestamp for %q, got %q", in, got)
		}
	}
}
