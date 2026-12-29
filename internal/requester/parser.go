package requester

import (
	"bufio"
	"doppelganger/config"
	"doppelganger/internal/utils"
	"fmt"
	"io"
	"net/http"
	"os"
)

// ParseRawRequest parses a raw HTTP request from a reader and populates the config.
func ParseRawRequest(r io.Reader, cfg *config.Config) error {
	reader := bufio.NewReader(r)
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
