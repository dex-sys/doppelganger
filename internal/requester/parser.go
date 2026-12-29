package requester

import (
	"bufio"
	"doppelganger/config"
	"doppelganger/internal/utils"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// normalizeRequestLine rewrites an HTTP/2 or HTTP/3 request line to HTTP/1.1.
// Tools like Burp export HTTP/2 requests as "GET /x HTTP/2", which Go's
// net/http parser rejects ("malformed HTTP version"). The protocol version in
// the file is irrelevant here because the request is rebuilt before sending
// (and the attack mode is chosen separately with -attack), so we downgrade the
// line purely to let the parser read it.
func normalizeRequestLine(line string) string {
	trimmed := strings.TrimRight(line, "\r\n")
	ending := line[len(trimmed):]
	for _, v := range []string{"HTTP/2.0", "HTTP/2", "HTTP/3.0", "HTTP/3"} {
		if strings.HasSuffix(trimmed, " "+v) {
			return strings.TrimSuffix(trimmed, " "+v) + " HTTP/1.1" + ending
		}
	}
	return line
}

// ParseRawRequest parses a raw HTTP request from a reader and populates the config.
func ParseRawRequest(r io.Reader, cfg *config.Config) error {
	src := bufio.NewReader(r)

	// Normalize the request line so HTTP/2/3 raw requests (e.g. from Burp) parse.
	firstLine, err := src.ReadString('\n')
	if err != nil && err != io.EOF {
		return err
	}
	reader := bufio.NewReader(io.MultiReader(strings.NewReader(normalizeRequestLine(firstLine)), src))

	req, err := http.ReadRequest(reader)
	if err != nil {
		return err
	}

	cfg.Method = req.Method

	// Handle URL
	scheme := "https"
	if cfg.Insecure {
		scheme = "http"
	}

	host := req.Host
	if host == "" {
		host = "localhost" // Fallback
	}

	cfg.URL = fmt.Sprintf("%s://%s%s", scheme, host, req.URL.Path)
	if req.URL.RawQuery != "" {
		cfg.URL += "?" + req.URL.RawQuery
	}

	// Handle Body
	bodyBytes, err := io.ReadAll(req.Body)
	if err == nil {
		cfg.Payload = string(bodyBytes)
		req.Body.Close()
	}

	// Handle Headers
	// Formatting headers as "Key: Value\nKey: Value"
	var headersStr string
	for name, values := range req.Header {
		for _, value := range values {
			headersStr += fmt.Sprintf("%s: %s\n", name, value)
		}
	}
	cfg.Headers = headersStr
	utils.Debug(cfg.Verbose, "Request parsed from reader")
	return nil
}

// LoadRequest loads the request from cfg.ReqFile.
func LoadRequest(cfg *config.Config) error {
	file, err := os.Open(cfg.ReqFile)
	if err != nil {
		return fmt.Errorf("error opening request file: %v", err)
	}
	defer file.Close()

	if err := ParseRawRequest(file, cfg); err != nil {
		return fmt.Errorf("error parsing request: %v", err)
	}
	utils.Debug(cfg.Verbose, "Loaded request from file: %s", cfg.ReqFile)
	return nil
}
