package tests

import (
	"testing"

	"doppelganger/config"
	"doppelganger/internal/requester"
)

func TestPrintRequest(t *testing.T) {
	cfg := &config.Config{
		Method:  "POST",
		URL:     "https://example.com/api",
		Headers: "Content-Type: application/json\nUser-Agent: Test",
		Payload: "{\"foo\": \"bar\"}",
	}

	// Just checking it doesn't panic for now
	requester.PrintRequest(cfg)
}
