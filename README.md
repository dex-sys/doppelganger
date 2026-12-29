# Doppelganger

**Doppelganger** is a high-performance, multi-modal Race Condition exploitation tool written in Go. It is designed to test web applications for concurrency vulnerabilities by synchronizing requests with extreme precision.

## Features

- **Multiple Attack Modes**:
  - **Flood**: Standard concurrent request flooding.
  - **Last-Byte Sync**: Synchronizes the sending of the last byte of the request body to maximize overlap.
  - **HTTP/2 Single Packet**: Multiplexes multiple requests into a single TCP packet using HTTP/2 frames for perfect server-side processing parallelism.
  - **HTTP/1.1 Pipelining**: For servers without HTTP/2 but with keep-alive, writes many requests back-to-back on a single socket in one operation and reads the responses in order (`-attack pipeline`).
- **Request Parsing**: Import raw requests directly from Burp Suite.
- **Payload Templating**: Dynamic payloads with UUIDs, timestamps, and random values to bypass caches or uniqueness checks.
- **Detailed Analysis**: Automatic analysis of response codes and sizes to identify potential race conditions.
- **Automatic Success Detection (Smart Diffing)**: Clusters responses by status, size and body fingerprint and flags the minority outliers as likely race winners — no manual filters needed. Enabled by default; disable with `-auto=false`.
- **Time-Based Analysis**: Reports latency statistics (min/p50/mean/p95/max/stddev) and flags responses slower than `mean + 2σ`. A *weak, supplementary* heuristic — an elevated time can hint at a DB lock, but network jitter usually dominates, so treat outliers as leads, not proof. Enabled by default; disable with `-timing=false`.
- **Warm-up Mode**: Pre-flight requests to prime the server's connection pool.

## Installation

Ensure you have Go 1.21+ installed.

```bash
git clone https://github.com/yourusername/doppelganger.git
cd doppelganger
make build
```

## Usage

### Basic Usage

Reflect a simple POST request 20 times:

```bash
./bin/doppelganger -url https://target.com/api/redeem -method POST -payload "code=GIFT10" -threads 20
```

### Modes

#### 1. Last-Byte Synchronization (Default for HTTP/1.1)

Delays the final byte of the request until all connections are ready, then releases them simultaneously.

```bash
./bin/doppelganger -url https://target.com/api/coupon -attack lastbyte -threads 30
```

#### 2. HTTP/2 Single Packet Attack (The "Magic" Bullet)

Uses HTTP/2 multiplexing to send multiple HEADERS or DATA frames in a single TCP packet.

```bash
./bin/doppelganger -url https://target.com/api/transfer -attack h2 -threads 50
```

### Using Burp Headers

Save a request from Burp Suite to a file (e.g., `req.txt`) and run:

```bash
./bin/doppelganger -req req.txt -attack h2 -threads 40
```

> **HTTP/2 requests from Burp** use a request line like `GET /path HTTP/2`. Doppelganger accepts these (and `HTTP/3`): the version in the file is normalized for parsing and the request is rebuilt before sending, so the actual protocol used is whatever you pick with `-attack`.

### Templating

You can use flexible placeholders in your URL, Headers, or Body:

- `{{uuid}}`: Random pseudo-UUID v4
- `{{int}}`: Random integer in `[0, 100000)`
- `{{random}}`: Random 8-character alphanumeric string
- `{{random_int:MIN:MAX}}`: Random integer in the inclusive range `[MIN, MAX]` (e.g. `{{random_int:1000:9999}}`)
- `{{ts}}` / `{{timestamp}}`: Current Unix timestamp (seconds)

Each occurrence is replaced independently, so repeated placeholders produce distinct values. Unknown or malformed placeholders are left untouched.

Example:
```bash
./bin/doppelganger -url "https://site.com/user/{{uuid}}/vote" -threads 10
```

## Disclaimer

This tool is for educational and security testing purposes only. Use it only on systems you own or have explicit permission to test. The authors are not responsible for any misuse.

## License

MIT License.
