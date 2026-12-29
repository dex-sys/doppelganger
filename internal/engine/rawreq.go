package engine

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// hostPort returns host:port for dialing, adding the scheme's default port when
// none is present. It uses url.Port/Hostname so IPv6 literals (e.g. [::1]) are
// handled correctly instead of a naive ":" substring check.
func hostPort(u *url.URL) string {
	if u.Port() != "" {
		return u.Host
	}
	port := "80"
	if u.Scheme == "https" {
		port = "443"
	}
	return net.JoinHostPort(u.Hostname(), port)
}

// parseHeaderLines parses a header block ("Name: Value" per line, LF- or
// CRLF-terminated) into trimmed (name, value) pairs. Blank and malformed lines
// are skipped.
func parseHeaderLines(block string) [][2]string {
	var out [][2]string
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if line == "" {
			continue
		}
		idx := strings.Index(line, ":")
		if idx <= 0 {
			continue
		}
		name := strings.TrimSpace(line[:idx])
		value := strings.TrimSpace(line[idx+1:])
		if name == "" {
			continue
		}
		out = append(out, [2]string{name, value})
	}
	return out
}

// isManagedHeader reports whether a header is set by the raw-request builder
// itself and must not be duplicated from the user's header block.
func isManagedHeader(name string) bool {
	switch strings.ToLower(name) {
	case "connection", "content-length", "transfer-encoding":
		return true
	}
	return false
}

// buildRawRequest assembles a well-formed HTTP/1.1 request as bytes. It emits a
// Host header (the user's own if present, case-insensitively, otherwise the
// given fallback host), re-emits user headers CRLF-terminated (dropping managed
// ones), then sets Connection and Content-Length. headers is the already
// templated header block; payload the already templated body.
func buildRawRequest(method, path, fallbackHost, headers, payload string, closeConn bool) []byte {
	pairs := parseHeaderLines(headers)

	hasHost := false
	for _, kv := range pairs {
		if strings.EqualFold(kv[0], "host") {
			hasHost = true
			break
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s %s HTTP/1.1\r\n", method, path)

	if !hasHost {
		fmt.Fprintf(&b, "Host: %s\r\n", fallbackHost)
	}
	for _, kv := range pairs {
		if isManagedHeader(kv[0]) {
			continue
		}
		fmt.Fprintf(&b, "%s: %s\r\n", kv[0], kv[1])
	}

	if closeConn {
		b.WriteString("Connection: close\r\n")
	} else {
		b.WriteString("Connection: keep-alive\r\n")
	}
	if payload != "" {
		fmt.Fprintf(&b, "Content-Length: %d\r\n", len(payload))
	}
	b.WriteString("\r\n")
	if payload != "" {
		b.WriteString(payload)
	}
	return []byte(b.String())
}
