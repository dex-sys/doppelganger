package requester

import (
	"crypto/tls"
	"doppelganger/config"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// MakeClient creates a configured HTTP client.
func MakeClient(cfg *config.Config) *http.Client {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: cfg.Insecure},
	}

	if cfg.Proxy != "" {
		proxyURL, err := url.Parse(cfg.Proxy)
		if err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	return &http.Client{
		Transport: transport,
		Timeout:   time.Duration(cfg.Timeout) * time.Second,
	}
}

// SendRequest sends the configured HTTP request and returns the response details.
func SendRequest(client *http.Client, cfg *config.Config) (*http.Response, []byte, time.Duration, error) {
	reqBody := strings.NewReader(cfg.Payload)
	req, err := http.NewRequest(cfg.Method, cfg.URL, reqBody)
	if err != nil {
		return nil, nil, 0, err
	}

	// Parse and add headers
	if cfg.Headers != "" {
		lines := strings.Split(cfg.Headers, "\n")
		for _, line := range lines {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				req.Header.Add(key, value)
			}
		}
	}

	// If Host header was manually set, update req.Host
	if host := req.Header.Get("Host"); host != "" {
		req.Host = host
	}

	// Measure the full round trip: request sent until the body is read, so the
	// duration is comparable to the raw-socket modes (lastbyte/pipeline).
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, time.Since(start), err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	duration := time.Since(start)
	if err != nil {
		return resp, nil, duration, err
	}

	return resp, bodyBytes, duration, nil
}
