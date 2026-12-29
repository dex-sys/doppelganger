package engine

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"doppelganger/config"
	"doppelganger/internal/requester"
	"doppelganger/internal/utils"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

// RunH2 executes the attack using HTTP/2 Multiplexing (Single Packet Attack).
func RunH2(cfg *config.Config) []Result {
	utils.Debug(cfg.Verbose, "Starting HTTP/2 Single Packet Attack with %d requests", cfg.Threads)

	results := make([]Result, cfg.Threads)
	// Label every result up front so reset/silent streams aren't mislabeled as
	// worker 0 in the output.
	for i := range results {
		results[i].ID = i
	}

	u, err := url.Parse(cfg.URL) // Base URL
	if err != nil {
		fmt.Printf("Error parsing URL: %v\n", err)
		return nil
	}

	// H2 runs over TLS; default to :443 when no port is given (IPv6-safe).
	host := u.Host
	if u.Port() == "" {
		host = net.JoinHostPort(u.Hostname(), "443")
	}

	// 1. Establish TLS Connection with ALPN "h2"
	tlsConfig := &tls.Config{
		InsecureSkipVerify: cfg.Insecure,
		NextProtos:         []string{"h2"},
	}

	conn, err := tls.Dial("tcp", host, tlsConfig)
	if err != nil {
		fmt.Printf("Error dialing TLS: %v\n", err)
		return nil
	}
	defer conn.Close()

	if conn.ConnectionState().NegotiatedProtocol != "h2" {
		fmt.Printf("Server did not negotiate h2 (got %s). Aborting.\n", conn.ConnectionState().NegotiatedProtocol)
		return nil
	}

	// 2. HTTP/2 Client Preface
	_, err = conn.Write([]byte(http2.ClientPreface))
	if err != nil {
		fmt.Printf("Error sending preface: %v\n", err)
		return nil
	}

	// 3. Send Initial SETTINGS frame
	framer := http2.NewFramer(conn, conn)
	err = framer.WriteSettings(
		http2.Setting{ID: http2.SettingInitialWindowSize, Val: 65535},
		http2.Setting{ID: http2.SettingMaxConcurrentStreams, Val: 1000},
	)
	if err != nil {
		fmt.Printf("Error writing SETTINGS: %v\n", err)
		return nil
	}

	// 4. Prepare the Attack Batch (HEADERS frames)
	var buf bytes.Buffer
	batchFramer := http2.NewFramer(&buf, nil)

	// HPACK Encoder
	var hpackBuf bytes.Buffer
	enc := hpack.NewEncoder(&hpackBuf)

	for i := 0; i < cfg.Threads; i++ {
		streamID := uint32(1 + (i * 2))

		// Apply Templates for unique request
		currentPayload := requester.ApplyTemplate(cfg.Payload)
		currentURLStr := requester.ApplyTemplate(cfg.URL)

		// Parse URL again to handle dynamic paths/queries
		curU, _ := url.Parse(currentURLStr)
		if curU.Scheme == "" {
			curU = u
		}

		hpackBuf.Reset()

		// Pseudo-headers
		enc.WriteField(hpack.HeaderField{Name: ":method", Value: cfg.Method})
		enc.WriteField(hpack.HeaderField{Name: ":scheme", Value: u.Scheme})
		enc.WriteField(hpack.HeaderField{Name: ":authority", Value: u.Host})
		path := curU.Path
		if path == "" {
			path = "/"
		}
		if curU.RawQuery != "" {
			path += "?" + curU.RawQuery
		}
		enc.WriteField(hpack.HeaderField{Name: ":path", Value: path})

		// Custom headers
		if cfg.Headers != "" {
			// Apply template to headers block
			headerStr := requester.ApplyTemplate(cfg.Headers)
			parts := strings.Split(headerStr, "\n")
			for _, p := range parts {
				if strings.Contains(p, ":") {
					kv := strings.SplitN(p, ":", 2)
					key := strings.TrimSpace(kv[0])
					val := strings.TrimSpace(kv[1])
					enc.WriteField(hpack.HeaderField{Name: strings.ToLower(key), Value: val})
				}
			}
		}

		endStream := len(currentPayload) == 0

		if err := batchFramer.WriteHeaders(http2.HeadersFrameParam{
			StreamID:      streamID,
			BlockFragment: hpackBuf.Bytes(),
			EndStream:     endStream,
			EndHeaders:    true,
		}); err != nil {
			fmt.Printf("Error building HEADERS frame for stream %d: %v\n", streamID, err)
			return nil
		}

		if len(currentPayload) > 0 {
			if err := batchFramer.WriteData(streamID, true, []byte(currentPayload)); err != nil {
				fmt.Printf("Error building DATA frame for stream %d: %v\n", streamID, err)
				return nil
			}
		}
	}

	// 5. FIRE!
	// Latency per stream is measured from this single synchronized write until
	// that stream's response HEADERS frame arrives (see read loop below).
	utils.Debug(cfg.Verbose, "Buffered %d bytes. Sending...", buf.Len())
	start := time.Now()

	_, err = conn.Write(buf.Bytes())
	if err != nil {
		fmt.Printf("Attack write failed: %v\n", err)
		return nil
	}
	utils.Debug(cfg.Verbose, "Sent! Listening for responses...")

	// 6. Read Results
	streamMap := make(map[uint32]int)
	for i := 0; i < cfg.Threads; i++ {
		streamMap[uint32(1+(i*2))] = i
	}

	completed := 0

	// Accumulate each stream's response body to fingerprint it for smart diffing.
	bodies := make(map[int][]byte)

	// Fingerprint every known stream's body on the way out — including the
	// GOAWAY early return and streams with an empty body (which map to the
	// "empty" marker via HashBody(nil)), so clusters match the other modes.
	defer func() {
		for _, idx := range streamMap {
			results[idx].BodyHash = HashBody(bodies[idx])
		}
	}()

	conn.SetReadDeadline(time.Now().Add(time.Duration(cfg.Timeout) * time.Second))

	// HPACK Decoder
	decoder := hpack.NewDecoder(4096, nil)

	for completed < cfg.Threads {
		f, err := framer.ReadFrame()
		if err != nil {
			utils.Debug(cfg.Verbose, "Read error/EOF: %v", err)
			break
		}

		switch f := f.(type) {
		case *http2.HeadersFrame:
			sid := f.StreamID
			if idx, ok := streamMap[sid]; ok {
				results[idx].Duration = time.Since(start)
				results[idx].ID = idx

				hf, _ := decoder.DecodeFull(f.HeaderBlockFragment())
				for _, h := range hf {
					if h.Name == ":status" {
						fmt.Sscanf(h.Value, "%d", &results[idx].StatusCode)
					}
				}
				if results[idx].StatusCode == 0 {
					results[idx].StatusCode = 200
				}

				if f.StreamEnded() {
					completed++
				}
			}

		case *http2.DataFrame:
			sid := f.StreamID
			if idx, ok := streamMap[sid]; ok {
				// Handle Extraction if enabled (for collision detection)
				if cfg.Grep != "" {
					if results[idx].Extracted == "" {
						found := ExtractValue(f.Data(), cfg.Grep)
						if found != "" {
							results[idx].Extracted = found
						}
					}
				}

				results[idx].Size += len(f.Data())
				bodies[idx] = append(bodies[idx], f.Data()...)
				if f.StreamEnded() {
					completed++
				}
			}

		case *http2.GoAwayFrame:
			utils.Debug(cfg.Verbose, "Server sent GOAWAY. Stopping.")
			return results

		case *http2.RSTStreamFrame:
			sid := f.StreamID
			if idx, ok := streamMap[sid]; ok {
				results[idx].StatusCode = 999
				completed++
			}
		}
	}

	// Body fingerprints are filled by the deferred loop above (covers GOAWAY too).
	utils.Debug(cfg.Verbose, "Attack finished.")
	return results
}
