package engine

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"doppelganger/config"
	"doppelganger/internal/requester"
	"doppelganger/internal/utils"
)

// RunPipeline sends many HTTP/1.1 requests back-to-back on a single socket
// (pipelining) and reads the responses in order. It targets servers that do not
// support HTTP/2 but keep connections alive. All requests are written in one
// syscall to minimize the gap between them.
//
// Note on timing: responses are read sequentially, so a response's Duration
// includes head-of-line blocking behind earlier responses. This is inherent to
// pipelining and is a weaker timing signal than the H2 mode.
func RunPipeline(cfg *config.Config) []Result {
	results := make([]Result, cfg.Threads)

	u, err := url.Parse(cfg.URL)
	if err != nil {
		fmt.Printf("Error parsing URL: %v\n", err)
		return nil
	}

	host := hostPort(u)

	// Build the pipelined batch of requests. The shared builder normalizes the
	// header block (CRLF, Host handling, dropping managed headers) so a header
	// value ending in a newline cannot desync the shared socket.
	var batch strings.Builder
	for i := 0; i < cfg.Threads; i++ {
		currentPayload := requester.ApplyTemplate(cfg.Payload)

		path := "/"
		if curU, perr := url.Parse(requester.ApplyTemplate(cfg.URL)); perr == nil {
			if curU.Path != "" {
				path = curU.Path
			}
			if curU.RawQuery != "" {
				path += "?" + curU.RawQuery
			}
		}

		headers := ""
		if cfg.Headers != "" {
			headers = requester.ApplyTemplate(cfg.Headers)
		}
		// Keep the connection alive between pipelined requests; close on the last
		// one so the server terminates the stream when it is done.
		closeConn := i == cfg.Threads-1
		batch.Write(buildRawRequest(cfg.Method, path, u.Host, headers, currentPayload, closeConn))
	}

	// Establish the connection.
	var conn net.Conn
	conf := &tls.Config{InsecureSkipVerify: cfg.Insecure}
	if u.Scheme == "https" {
		conn, err = tls.Dial("tcp", host, conf)
	} else {
		conn, err = net.Dial("tcp", host)
	}
	if err != nil {
		fmt.Printf("Error dialing: %v\n", err)
		return nil
	}
	defer conn.Close()

	// FIRE: write every request in a single operation.
	utils.Debug(cfg.Verbose, "Pipelining %d requests in one write (%d bytes)", cfg.Threads, batch.Len())
	timeout := time.Duration(cfg.Timeout) * time.Second
	conn.SetWriteDeadline(time.Now().Add(timeout))
	start := time.Now()
	if _, err = conn.Write([]byte(batch.String())); err != nil {
		fmt.Printf("Pipeline write failed: %v\n", err)
		return nil
	}

	// Read the responses in order. Each response's Duration is the inter-arrival
	// gap since the previous completion (the first since "fire"), so head-of-line
	// blocking does not smear a single slow request across all later ones. The
	// read deadline is reset per response so Timeout applies to each, not to the
	// whole batch.
	reader := bufio.NewReader(conn)
	prev := start
	for i := 0; i < cfg.Threads; i++ {
		conn.SetReadDeadline(time.Now().Add(timeout))
		resp, rerr := http.ReadResponse(reader, &http.Request{Method: cfg.Method})
		if rerr != nil {
			utils.Debug(cfg.Verbose, "Response %d read failed: %v", i, rerr)
			results[i] = Result{ID: i, StatusCode: 0, Duration: time.Since(prev)}
			// The connection is unusable; the rest cannot be read either.
			for j := i + 1; j < cfg.Threads; j++ {
				results[j] = Result{ID: j, StatusCode: 0}
			}
			break
		}

		body, berr := io.ReadAll(resp.Body)
		resp.Body.Close()
		now := time.Now()
		duration := now.Sub(prev)
		prev = now

		if berr != nil {
			// Body truncated by the deadline: mark failed rather than hashing a
			// partial body as if it were complete.
			utils.Debug(cfg.Verbose, "Response %d body read failed: %v", i, berr)
			results[i] = Result{ID: i, StatusCode: 0, Duration: duration}
			for j := i + 1; j < cfg.Threads; j++ {
				results[j] = Result{ID: j, StatusCode: 0}
			}
			break
		}

		var extracted string
		if cfg.Grep != "" {
			extracted = ExtractValue(body, cfg.Grep)
		}

		results[i] = Result{
			ID:         i,
			StatusCode: resp.StatusCode,
			Size:       len(body),
			Duration:   duration,
			Extracted:  extracted,
			BodyHash:   HashBody(body),
		}
	}

	utils.Debug(cfg.Verbose, "Pipeline finished.")
	return results
}
