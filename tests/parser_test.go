package tests

import (
	"os"
	"strings"
	"testing"

	"doppelganger/config"
	"doppelganger/internal/requester"
)

func TestParseBurpRequest(t *testing.T) {
	t.Run("Simple_GET", func(t *testing.T) {
		reqStr := "GET https://example.com/ HTTP/1.1\r\nHost: example.com\r\n\r\n"
		r := strings.NewReader(reqStr)
		cfg := &config.Config{}

		err := requester.ParseRawRequest(r, cfg)
		if err != nil {
			t.Fatalf("Failed to parse: %v", err)
		}

		if cfg.Method != "GET" {
			t.Errorf("Expected method GET, got %s", cfg.Method)
		}
	})

	t.Run("POST_with_Form_Data", func(t *testing.T) {
		reqStr := "POST /login HTTP/1.1\r\nHost: example.com\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 15\r\n\r\nuser=admin&pw=1"
		r := strings.NewReader(reqStr)
		cfg := &config.Config{}

		err := requester.ParseRawRequest(r, cfg)
		if err != nil {
			t.Fatalf("Failed to parse: %v", err)
		}

		if cfg.Method != "POST" {
			t.Errorf("Expected method POST, got %s", cfg.Method)
		}
		if cfg.Payload != "user=admin&pw=1" {
			t.Errorf("Expected payload 'user=admin&pw=1', got '%s'", cfg.Payload)
		}
	})

	t.Run("POST_with_JSON", func(t *testing.T) {
		reqStr := "POST /api/v1/user HTTP/1.1\r\nHost: api.example.com\r\nContent-Type: application/json\r\nContent-Length: 11\r\n\r\n{\"id\": 123}"
		r := strings.NewReader(reqStr)
		cfg := &config.Config{}

		err := requester.ParseRawRequest(r, cfg)
		if err != nil {
			t.Fatalf("Failed to parse: %v", err)
		}

		if cfg.Method != "POST" {
			t.Errorf("Expected method POST, got %s", cfg.Method)
		}
		if cfg.Payload != "{\"id\": 123}" {
			t.Errorf("Expected payload '{\"id\": 123}', got '%s'", cfg.Payload)
		}
	})

	t.Run("GET_with_Query_Params", func(t *testing.T) {
		reqStr := "GET /search?q=test HTTP/1.1\r\nHost: example.com\r\n\r\n"
		r := strings.NewReader(reqStr)
		cfg := &config.Config{}

		err := requester.ParseRawRequest(r, cfg)
		if err != nil {
			t.Fatalf("Failed to parse: %v", err)
		}

		if cfg.Method != "GET" {
			t.Errorf("Expected method GET, got %s", cfg.Method)
		}
	})

	t.Run("Custom_Headers", func(t *testing.T) {
		reqStr := "GET / HTTP/1.1\r\nHost: example.com\r\nX-Custom-Header: True\r\nUser-Agent: Doppelganger\r\n\r\n"
		r := strings.NewReader(reqStr)
		cfg := &config.Config{}

		err := requester.ParseRawRequest(r, cfg)
		if err != nil {
			t.Fatalf("Failed to parse: %v", err)
		}

		if cfg.Headers == "" {
			t.Error("Expected headers, got empty string")
		}
	})

	t.Run("Malformed_Empty", func(t *testing.T) {
		r := strings.NewReader("")
		cfg := &config.Config{}
		err := requester.ParseRawRequest(r, cfg)
		if err == nil {
			t.Error("Expected error for empty request, got nil")
		}
	})

	t.Run("Malformed_NoMethod", func(t *testing.T) {
		r := strings.NewReader("Just some random text\r\n\r\n")
		cfg := &config.Config{}
		err := requester.ParseRawRequest(r, cfg)
		if err == nil {
			t.Error("Expected error for malformed request line, got nil")
		}
	})
}

func TestLoadRequest(t *testing.T) {
	// Create temp file
	tmpfile, err := os.CreateTemp("", "request_*.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name()) // clean up

	content := "GET / HTTP/1.1\r\nHost: localhost\r\n\r\n"
	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	t.Run("Success", func(t *testing.T) {
		cfg := &config.Config{ReqFile: tmpfile.Name()}
		if err := requester.LoadRequest(cfg); err != nil {
			t.Errorf("LoadRequest failed: %v", err)
		}
		if cfg.Method != "GET" {
			t.Errorf("Expected GET, got %s", cfg.Method)
		}
	})

	t.Run("FileNotFound", func(t *testing.T) {
		cfg := &config.Config{ReqFile: "non_existent_file.txt"}
		if err := requester.LoadRequest(cfg); err == nil {
			t.Error("Expected error for non-existent file, got nil")
		}
	})
}
