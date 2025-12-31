package tests

import (
	"os"
	"strings"
	"testing"

	"doppelganger/config"
	"doppelganger/internal/requester"
)

func TestParseBurpRequest(t *testing.T) {
	tests := []struct {
		name            string
		rawRequest      string
		expectedMethod  string
		expectedURL     string // Assumes https and no query params unless specified
		expectedPayload string
		expectedHeaders []string
	}{
		{
			name: "Simple GET",
			rawRequest: "GET /api/status HTTP/1.1\r\n" +
				"Host: api.example.com\r\n" +
				"User-Agent: TestAgent\r\n" +
				"\r\n",
			expectedMethod:  "GET",
			expectedURL:     "https://api.example.com/api/status",
			expectedPayload: "",
			expectedHeaders: []string{"User-Agent: TestAgent"},
		},
		{
			name: "POST with Form Data",
			rawRequest: "POST /login HTTP/1.1\r\n" +
				"Host: example.com\r\n" +
				"Content-Type: application/x-www-form-urlencoded\r\n" +
				"Content-Length: 15\r\n" +
				"\r\n" +
				"user=admin&pw=1",
			expectedMethod:  "POST",
			expectedURL:     "https://example.com/login",
			expectedPayload: "user=admin&pw=1",
			expectedHeaders: []string{"Content-Type: application/x-www-form-urlencoded"},
		},
		{
			name: "POST with JSON",
			rawRequest: "POST /api/create HTTP/1.1\r\n" +
				"Host: api.test.com\r\n" +
				"Content-Type: application/json\r\n" +
				"Content-Length: 16\r\n" +
				"\r\n" +
				"{\"key\": \"value\"}",
			expectedMethod:  "POST",
			expectedURL:     "https://api.test.com/api/create",
			expectedPayload: "{\"key\": \"value\"}",
			expectedHeaders: []string{"Content-Type: application/json"},
		},
		{
			name: "GET with Query Params",
			rawRequest: "GET /search?q=test&page=1 HTTP/1.1\r\n" +
				"Host: search.com\r\n" +
				"\r\n",
			expectedMethod:  "GET",
			expectedURL:     "https://search.com/search?q=test&page=1",
			expectedPayload: "",
			expectedHeaders: []string{},
		},
		{
			name: "Custom Headers",
			rawRequest: "GET / HTTP/1.1\r\n" +
				"Host: example.org\r\n" +
				"X-Custom-Header: 12345\r\n" +
				"Authorization: Bearer token\r\n" +
				"\r\n",
			expectedMethod:  "GET",
			expectedURL:     "https://example.org/",
			expectedPayload: "",
			expectedHeaders: []string{"X-Custom-Header: 12345", "Authorization: Bearer token"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temp file for each test case
			tmpfile, err := os.CreateTemp("", "request_*.txt")
			if err != nil {
				t.Fatal(err)
			}
			defer os.Remove(tmpfile.Name())

			if _, err := tmpfile.Write([]byte(tt.rawRequest)); err != nil {
				t.Fatal(err)
			}
			if err := tmpfile.Close(); err != nil {
				t.Fatal(err)
			}

			cfg := &config.Config{
				ReqFile: tmpfile.Name(),
			}

			requester.ParseBurpRequest(cfg)

			if cfg.Method != tt.expectedMethod {
				t.Errorf("Method: expected %s, got %s", tt.expectedMethod, cfg.Method)
			}

			if cfg.URL != tt.expectedURL {
				t.Errorf("URL: expected %s, got %s", tt.expectedURL, cfg.URL)
			}

			if cfg.Payload != tt.expectedPayload {
				t.Errorf("Payload: expected %q, got %q", tt.expectedPayload, cfg.Payload)
			}

			for _, header := range tt.expectedHeaders {
				if !strings.Contains(cfg.Headers, header) {
					t.Errorf("Headers: expected to contain %q, got %q", header, cfg.Headers)
				}
			}
		})
	}
}
