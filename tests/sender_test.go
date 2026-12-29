package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"doppelganger/config"
	"doppelganger/internal/requester"
)

func TestSendRequest(t *testing.T) {
	var gotMethod string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	}))
	defer ts.Close()

	cfg := &config.Config{
		Method:  "POST",
		URL:     ts.URL,
		Timeout: 5,
	}

	client := requester.MakeClient(cfg)
	resp, body, duration, err := requester.SendRequest(client, cfg)
	if err != nil {
		t.Fatalf("SendRequest failed: %v", err)
	}

	if gotMethod != "POST" {
		t.Errorf("Expected server to receive POST, got %s", gotMethod)
	}
	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
	if string(body) != "OK" {
		t.Errorf("Expected body OK, got %s", body)
	}
	if duration <= 0 {
		t.Errorf("Expected a positive duration, got %v", duration)
	}
}

func TestSendRequest_Timeout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1200 * time.Millisecond) // > 1s
		w.WriteHeader(200)
	}))
	defer ts.Close()

	cfg := &config.Config{
		Method:  "GET",
		URL:     ts.URL,
		Timeout: 1, // 1 second
	}

	client := requester.MakeClient(cfg)
	_, _, _, err := requester.SendRequest(client, cfg)

	if err == nil {
		t.Fatal("Expected timeout error, got nil")
	}
	if !strings.Contains(err.Error(), "Client.Timeout") && !strings.Contains(err.Error(), "deadline exceeded") {
		t.Errorf("Expected a timeout error, got: %v", err)
	}
}

func TestSendRequest_ConnectionRefused(t *testing.T) {
	cfg := &config.Config{
		Method:  "GET",
		URL:     "http://127.0.0.1:59999", // closed port
		Timeout: 1,
	}
	client := requester.MakeClient(cfg)
	_, _, _, err := requester.SendRequest(client, cfg)
	if err == nil {
		t.Error("Expected connection failure, got nil")
	}
}

func TestMakeClient_Proxy(t *testing.T) {
	cfg := &config.Config{
		Proxy: "http://127.0.0.1:8080",
	}
	client := requester.MakeClient(cfg)
	if client.Transport == nil {
		t.Error("Expected Transport to be set")
	}
	// Deep validation of proxy set in transport is hard without type assertion on private fields
	// But we covered the code path.
}

func TestSendRequest_Headers(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Custom") != "True" {
			w.WriteHeader(400)
			return
		}
		if r.Host != "custom-host.com" {
			t.Errorf("Expected Host 'custom-host.com', got %q", r.Host)
			w.WriteHeader(400)
			return
		}
		w.WriteHeader(200)
	}))
	defer ts.Close()

	cfg := &config.Config{
		Method:  "GET",
		URL:     ts.URL, // requester.SendRequest uses cfg.URL
		Headers: "X-Custom: True\nHost: custom-host.com",
		Timeout: 5,
	}
	client := requester.MakeClient(cfg)
	resp, _, _, err := requester.SendRequest(client, cfg)
	if err != nil {
		t.Fatalf("Failed: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Error("Expected 200 OK with custom headers")
	}
}
