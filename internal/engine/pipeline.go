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

	host := u.Host
	if !strings.Contains(host, ":") {
		if u.Scheme == "https" {
			host += ":443"
		} else {
			host += ":80"
		}
	}

	// Build the pipelined batch of requests.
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

		fmt.Fprintf(&batch, "%s %s HTTP/1.1\r\n", cfg.Method, path)
		if !strings.Contains(cfg.Headers, "Host:") {
			fmt.Fprintf(&batch, "Host: %s\r\n", u.Host)
		}
		// Keep the connection alive between pipelined requests; close on the last
		// one so the server terminates the stream when it is done.
		if i == cfg.Threads-1 {
			fmt.Fprintf(&batch, "Connection: close\r\n")
		} else {
			fmt.Fprintf(&batch, "Connection: keep-alive\r\n")
		}
		if cfg.Headers != "" {
			fmt.Fprintf(&batch, "%s\r\n", requester.ApplyTemplate(cfg.Headers))
		}
		if currentPayload != "" {
			fmt.Fprintf(&batch, "Content-Length: %d\r\n", len(currentPayload))
		}
		fmt.Fprintf(&batch, "\r\n")
		if currentPayload != "" {
			batch.WriteString(currentPayload)
		}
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
	start := time.Now()
	if _, err = conn.Write([]byte(batch.String())); err != nil {
		fmt.Printf("Pipeline write failed: %v\n", err)
		return nil
	}

	// Read the responses in order.
	conn.SetReadDeadline(time.Now().Add(time.Duration(cfg.Timeout) * time.Second))
	reader := bufio.NewReader(conn)
	for i := 0; i < cfg.Threads; i++ {
		resp, rerr := http.ReadResponse(reader, &http.Request{Method: cfg.Method})
		if rerr != nil {
			utils.Debug(cfg.Verbose, "Response %d read failed: %v", i, rerr)
			results[i] = Result{ID: i, StatusCode: 0, Duration: time.Since(start)}
			// The connection is unusable; the rest cannot be read either.
			for j := i + 1; j < cfg.Threads; j++ {
				results[j] = Result{ID: j, StatusCode: 0}
			}
			break
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		duration := time.Since(start)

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
