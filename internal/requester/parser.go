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

// ParseBurpRequest parses a raw request captured from Burp Suite.
// Put your parsing logic here as requested.
func ParseBurpRequest(cfg *config.Config) {
	file, err := os.Open(cfg.ReqFile)
	if err != nil {
		fmt.Printf("Error opening request file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	req, err := http.ReadRequest(reader)
	if err != nil {
		fmt.Printf("Error parsing request: %v\n", err)
		os.Exit(1)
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
	utils.Debug(cfg.Verbose, "Request parsed: %+v", cfg.ReqFile)
}
