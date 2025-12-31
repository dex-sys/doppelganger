package tests

import (
	"strings"
	"testing"

	"doppelganger/internal/requester"
)

func TestApplyTemplate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains []string // Strings that should NOT appear or should appear?
		// We can't verify exact output for random values easily.
		// So we check if the placeholder is gone and replaced by something valid.
	}{
		{"UUID", "User: {{uuid}}", []string{"-"}},
		{"Int", "ID: {{int}}", []string{}},
		{"Random", "Nonce: {{random}}", []string{}},
		{"Timestamp", "Time: {{ts}}", []string{}},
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
