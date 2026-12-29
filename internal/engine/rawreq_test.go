package engine

import (
	"strings"
	"testing"
)

// splitReq returns the header section and body of a raw request, and the number
// of blank-line (\r\n\r\n) separators found (must be exactly 1).
func splitReq(raw []byte) (headers, body string, seps int) {
	s := string(raw)
	seps = strings.Count(s, "\r\n\r\n")
	idx := strings.Index(s, "\r\n\r\n")
	if idx < 0 {
		return s, "", seps
	}
	return s[:idx], s[idx+4:], seps
}

// Regression for the pipeline header-desync: a header block ending in a newline
// (as produced from a -req import) must not introduce a premature blank line
// that would split headers from the body early.
func TestBuildRawRequest_TrailingNewlineHeaders(t *testing.T) {
	raw := buildRawRequest("POST", "/login", "fallback.com", "A: 1\nHost: real.com\n", "user=admin", true)
	headers, body, seps := splitReq(raw)

	if seps != 1 {
		t.Fatalf("Expected exactly one header/body separator, got %d.\n%q", seps, raw)
	}
	if body != "user=admin" {
		t.Errorf("Body corrupted; got %q", body)
	}
	if !strings.Contains(headers, "Content-Length: 10") {
		t.Errorf("Expected correct Content-Length in headers:\n%s", headers)
	}
}

// Regression for the Host substring check: a user header merely containing
// "Host:" (e.g. X-Forwarded-Host) must not suppress the real Host line.
func TestBuildRawRequest_ForwardedHostDoesNotSuppressHost(t *testing.T) {
	raw := buildRawRequest("GET", "/", "real.com", "X-Forwarded-Host: evil.com", "", false)
	headers, _, _ := splitReq(raw)
	if !strings.Contains(headers, "Host: real.com\r\n") {
		t.Errorf("Expected fallback Host to be emitted:\n%s", headers)
	}
}

// A user-supplied Host (any case) is used verbatim and not duplicated.
func TestBuildRawRequest_UserHostUsedOnce(t *testing.T) {
	raw := buildRawRequest("GET", "/", "fallback.com", "host: user.com", "", false)
	headers, _, _ := splitReq(raw)
	if strings.Contains(headers, "Host: fallback.com") {
		t.Errorf("Fallback Host should not be added when user supplies one:\n%s", headers)
	}
	if n := strings.Count(strings.ToLower(headers), "host:"); n != 1 {
		t.Errorf("Expected exactly one Host header, got %d:\n%s", n, headers)
	}
}

// Managed headers from the user block are dropped so they aren't duplicated.
func TestBuildRawRequest_DropsManagedHeaders(t *testing.T) {
	raw := buildRawRequest("POST", "/", "h.com", "Content-Length: 999\nConnection: keep-alive\nX-Keep: yes", "ab", true)
	headers, _, _ := splitReq(raw)
	if strings.Contains(headers, "Content-Length: 999") {
		t.Errorf("User Content-Length should be dropped:\n%s", headers)
	}
	if !strings.Contains(headers, "Content-Length: 2") {
		t.Errorf("Expected computed Content-Length: 2:\n%s", headers)
	}
	if c := strings.Count(headers, "Connection:"); c != 1 {
		t.Errorf("Expected exactly one Connection header, got %d:\n%s", c, headers)
	}
	if !strings.Contains(headers, "X-Keep: yes\r\n") {
		t.Errorf("Non-managed user header should be preserved:\n%s", headers)
	}
}
