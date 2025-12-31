package tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"doppelganger/config"
	"doppelganger/internal/requester"
)

func TestSendRequest(t *testing.T) {
	// Create a mock server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check Method
		if r.Method != "POST" {
			t.Errorf("Expected POST, got %s", r.Method)
		}
		// Check Headers
		if r.Header.Get("X-Test") != "True" {
			t.Errorf("Expected X-Test: True, got %s", r.Header.Get("X-Test"))
		}
		// Check Body (simplified)
		// ...

		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "Response Body")
	}))
	defer ts.Close()

	cfg := &config.Config{
		Method:  "POST",
		URL:     ts.URL, // Use the mock server URL
		Headers: "X-Test: True",
		Payload: "test payload",
		Timeout: 5,
	}

	client := requester.MakeClient(cfg)
	resp, body, duration, err := requester.SendRequest(client, cfg)

	if err != nil {
		t.Fatalf("SendRequest failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected 200 OK, got %d", resp.StatusCode)
	}

	if string(body) != "Response Body" {
		t.Errorf("Expected 'Response Body', got '%s'", string(body))
	}

	if duration == 0 {
		t.Error("Duration should be > 0")
	}
}
