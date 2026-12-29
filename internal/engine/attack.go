package engine

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"

	"doppelganger/config"
	"doppelganger/internal/requester"
	"doppelganger/internal/utils"
)

// Start executes the attack based on the configuration.
func Start(cfg *config.Config) {
	utils.Debug(cfg.Verbose, "Initializing attack with %d threads (Mode: %s, Repeat: %d, Delay: %dms)", cfg.Threads, cfg.AttackType, cfg.Repeat, cfg.Delay)

	if cfg.WarmUp {
		PerformWarmUp(cfg)
	}

	for i := 0; i < cfg.Repeat; i++ {
		if cfg.Repeat > 1 {
			fmt.Printf("\n--- Round %d/%d ---\n", i+1, cfg.Repeat)
		}

		var results []Result
		if cfg.AttackType == "lastbyte" {
			results = RunLastByte(cfg)
		} else if cfg.AttackType == "h2" {
			results = RunH2(cfg)
		} else if cfg.AttackType == "pipeline" {
			results = RunPipeline(cfg)
		} else {
			results = RunFlood(cfg)
		}

		Analyze(results, cfg)

		if i < cfg.Repeat-1 && cfg.Delay > 0 {
			utils.Debug(cfg.Verbose, "Sleeping for %dms...", cfg.Delay)
			time.Sleep(time.Duration(cfg.Delay) * time.Millisecond)
		}
	}
}

// RunFlood executes the concurrent request flood using standard HTTP client.
func RunFlood(cfg *config.Config) []Result {
	gate := NewGate(cfg.Threads)
	var wg sync.WaitGroup
	wg.Add(cfg.Threads)

	results := make([]Result, cfg.Threads)

	for i := 0; i < cfg.Threads; i++ {
		go func(id int) {
			defer wg.Done()

			// Apply templates to Payload and URL for this request
			// Note: modifying cfg copy or passing values? SendRequest takes cfg.
			// We should create a temporary config or modify SendRequest to take values.
			// Ideally SendRequest should just take the final payload.
			// But SendRequest uses cfg.Payload.

			// Let's modify cfg locally (copying struct).
			localCfg := *cfg
			localCfg.Payload = requester.ApplyTemplate(cfg.Payload)
			localCfg.URL = requester.ApplyTemplate(cfg.URL) // Also template URL params

			client := requester.MakeClient(&localCfg)
			utils.Debug(cfg.Verbose, "Worker %d ready", id)
			gate.Ready()

			// duration is the full round trip (request sent -> body read),
			// measured inside SendRequest. See RunLastByte/RunH2 for the raw-socket
			// equivalents; all three measure "fire -> response".
			resp, body, duration, err := requester.SendRequest(client, &localCfg)
			if err != nil {
				utils.Debug(cfg.Verbose, "Worker %d failed: %v", id, err)
				results[id] = Result{ID: id, StatusCode: 0, Size: 0, Duration: duration}
				return
			}
			// Note: SendRequest already drains and closes resp.Body.

			status := resp.StatusCode
			size := len(body)

			var extracted string
			if cfg.Grep != "" {
				extracted = ExtractValue(body, cfg.Grep)
			}

			results[id] = Result{
				ID:         id,
				StatusCode: status,
				Size:       size,
				Duration:   duration,
				Extracted:  extracted,
				BodyHash:   HashBody(body),
			}

			// Live output for verbose
			utils.Debug(cfg.Verbose, "Worker %d finished: %d (%d bytes)", id, status, size)

		}(i)
	}

	utils.Debug(cfg.Verbose, "Waiting for all workers to be ready...")
	gate.Open()
	utils.Debug(cfg.Verbose, "Gate opened! Attack started.")
	wg.Wait()
	utils.Debug(cfg.Verbose, "Attack finished.")

	return results
}

// RunLastByte executes the attack by synchronizing the sending of the last byte of the request.
func RunLastByte(cfg *config.Config) []Result {
	gate := NewGate(cfg.Threads)
	var wg sync.WaitGroup
	wg.Add(cfg.Threads)

	results := make([]Result, cfg.Threads)

	// Pre-parse the Base URL to avoid repeating it (assuming host doesn't change via template? Host header might. TLS host shouldn't.)
	// If the template changes the Hostname, that's complex. Assuming template only changes path/query/payload.
	u, err := url.Parse(cfg.URL)
	if err != nil {
		fmt.Printf("Error parsing URL: %v\n", err)
		return nil
	}

	host := u.Host
	if !strings.Contains(host, ":") {
		if u.Scheme == "https" {
			host += ":443"
		} else {
			host += ":80"
		}
	}

	for i := 0; i < cfg.Threads; i++ {
		go func(id int) {
			defer wg.Done()

			// Dynamic payload/headers per thread
			currentPayload := requester.ApplyTemplate(cfg.Payload)
			currentURLStr := requester.ApplyTemplate(cfg.URL)

			// Re-parse URL in case path/query changed
			curU, _ := url.Parse(currentURLStr)
			path := curU.Path
			if path == "" {
				path = "/"
			}
			if curU.RawQuery != "" {
				path += "?" + curU.RawQuery
			}

			// Build the raw request
			var reqBuilder strings.Builder
			fmt.Fprintf(&reqBuilder, "%s %s HTTP/1.1\r\n", cfg.Method, path)
			if !strings.Contains(cfg.Headers, "Host:") {
				fmt.Fprintf(&reqBuilder, "Host: %s\r\n", u.Host) // Use original host for safety
			}
			fmt.Fprintf(&reqBuilder, "Connection: close\r\n")

			if cfg.Headers != "" {
				fmt.Fprintf(&reqBuilder, "%s\r\n", requester.ApplyTemplate(cfg.Headers)) // Apply to headers too
			}

			if currentPayload != "" {
				fmt.Fprintf(&reqBuilder, "Content-Length: %d\r\n", len(currentPayload))
			}

			fmt.Fprintf(&reqBuilder, "\r\n") // End of headers

			headerBytes := []byte(reqBuilder.String())
			payloadBytes := []byte(currentPayload)
			fullRequest := append(headerBytes, payloadBytes...)

			if len(fullRequest) == 0 {
				results[id] = Result{ID: id, StatusCode: 0}
				gate.Ready()
				return
			}

			lastByteIndex := len(fullRequest) - 1
			initialPart := fullRequest[:lastByteIndex]
			lastByte := fullRequest[lastByteIndex:]

			// Establish TCP connection
			var conn net.Conn
			var err error

			conf := &tls.Config{InsecureSkipVerify: cfg.Insecure}
			if u.Scheme == "https" {
				conn, err = tls.Dial("tcp", host, conf)
			} else {
				conn, err = net.Dial("tcp", host)
			}

			if err != nil {
				utils.Debug(cfg.Verbose, "Worker %d dial failed: %v", id, err)
				gate.Ready()
				results[id] = Result{ID: id, StatusCode: 0}
				return
			}
			defer conn.Close()

			// Send everything but last byte
			_, err = conn.Write(initialPart)
			if err != nil {
				utils.Debug(cfg.Verbose, "Worker %d partial write failed: %v", id, err)
				gate.Ready()
				results[id] = Result{ID: id, StatusCode: 0}
				return
			}

			utils.Debug(cfg.Verbose, "Worker %d ready (partial sent)", id)
			gate.Ready()

			// Attack: Send last byte. Latency is measured from the synchronized
			// "fire" (releasing the final byte) until the server's response is
			// read, so Duration reflects server processing time, not just the
			// write syscall.
			start := time.Now()
			_, err = conn.Write(lastByte)
			if err != nil {
				utils.Debug(cfg.Verbose, "Worker %d final write failed: %v", id, err)
				results[id] = Result{ID: id, StatusCode: 0, Duration: time.Since(start)}
				return
			}

			// Read response (basic)
			buf := make([]byte, 4096)
			conn.SetReadDeadline(time.Now().Add(time.Duration(cfg.Timeout) * time.Second))
			n, _ := conn.Read(buf)
			duration := time.Since(start)

			statusCode := 0
			size := 0

			if n > 0 {
				size = n
				respStr := string(buf[:n])
				statusLine := strings.SplitN(respStr, "\r\n", 2)[0]
				parts := strings.Split(statusLine, " ")
				if len(parts) >= 2 {
					fmt.Sscanf(parts[1], "%d", &statusCode)
				}
			}

			var extracted string
			if cfg.Grep != "" && n > 0 {
				extracted = ExtractValue(buf[:n], cfg.Grep)
			}

			results[id] = Result{
				ID:         id,
				StatusCode: statusCode,
				Size:       size,
				Duration:   duration,
				Extracted:  extracted,
				BodyHash:   HashBody(buf[:n]),
			}

		}(i)
	}

	utils.Debug(cfg.Verbose, "Waiting for workers...")
	gate.Open()
	utils.Debug(cfg.Verbose, "Gate opened! Last bytes released.")
	wg.Wait()
	utils.Debug(cfg.Verbose, "Attack finished.")

	return results
}
