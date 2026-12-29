# Doppelganger: Race Condition Exploitation Tool

## 1. Attack Concept: Race Condition

A **Race Condition** is a vulnerability that occurs when a computer system attempts to perform two or more operations at the same time, but due to the nature of the logic or hardware, the operations are not executed in the correct or intended sequence, or even at once.

In the context of web applications, this usually happens in the time window between the moment the application **checks** a condition (e.g., "does the user have enough balance?") and the moment it **uses** that information to perform an action (e.g., "deduct balance and deliver product"). This is known as **TOCTOU** (Time-of-Check to Time-of-Use).

**Doppelganger** is a tool designed to exploit these timing windows by sending multiple simultaneous requests ("threads" or "streams") so that they reach the server and are processed in parallel, attempting to "win the race" against the database logic or server state.

---

## 2. Why it Works 

The attack works because most databases and web servers handle concurrency by "isolating" transactions, but if the application logic is not explicitly protected (with appropriate locks or atomic transactions), multiple threads can read the same valid initial state before any of them updates it.

### Vulnerable Logic Example (Pseudocode)

Imagine an online store with a single-use discount coupon:

```go
func ApplyCoupon(user User, coupon string) {
    // 1. CHECK (Time-of-Check)
    // The application checks if the coupon has already been used.
    if Database.IsUsed(user.ID, coupon) {
        return Error("This coupon has already been used")
    }

    // --- RACE WINDOW ---
    // Here a few milliseconds may pass while the CPU processes,
    // or waits for the database, or an external API.
    // If 20 requests arrive at this precise instant,
    // all will pass the check in step 1 because none have reached step 2 yet.
    // ----------------------------------------

    // 2. USE (Time-of-Use)
    // The application marks the coupon as used and applies the discount.
    Database.MarkAsUsed(user.ID, coupon) 
    Database.ApplyDiscount(user.ID, 10.00)
}
```

**Doppelganger** floods the server with synchronized requests so that they all execute the line `if Database.IsUsed(...)` at the same time. If 10 requests pass that `if` simultaneously, the discount will be applied 10 times before the first request manages to execute `MarkAsUsed`.

---

## 3. Types of Attacks

Thanks to Doppelganger, different variants of this attack can be automated:

*   **Limit Overrun:** Exceeding business logic limits. E.g., "Maximum 2 transfers per day", "Vote only once".
*   **Coupon Stacking:** Applying a single-use discount coupon multiple times.
*   **Inventory Bypass:** Buying or reserving items when only 1 is left in stock, allowing multiple users (or the same one) to buy the same last item.
*   **Double Spending (Crypto/Financial):** Spending the same balance in two different transactions simultaneously.
*   **Multi-Step Flows:** Bypassing controls in multi-step flows (e.g., completing a 2FA verification step multiple times to skip logic).

---

## 4. Dangers and Impact

The impact of Race Conditions is usually **CRITICAL** because it directly affects data integrity and financial logic.

*   **Direct Financial Losses:** Attackers can multiply money, get free products, or empty other people's accounts. For example, on an exchange, if you withdraw money and sell crypto at the same time, you could duplicate your funds.
*   **Data Corruption:** The database state becomes inconsistent (e.g., negative stock: -5 items sold). This can break the application or cause serious logistical problems.
*   **Security Bypass:** Skipping login attempt limits, evading IP bans (if the block takes time to apply), or skipping 2FA validations.
*   **Logical Denial of Service:** A user could hog limited resources (movie tickets, medical appointments) in milliseconds, preventing legitimate use.

It's not just about "applying a coupon and that's it", but about the ability to violate the fundamental rules of business consistency.

---

## 5. Attack Modes and Implementation

Doppelganger implements three main strategies to maximize the probability of collision.

### A. Flood Mode (Basic Synchronization)
Uses Go concurrency (`goroutines`) with a "gate" (`Gate`) using barriers (`sync.WaitGroup`). Prepares all connections and releases them at the same time.

*From file `internal/engine/sync.go` and `attack.go`:*
```go
// Gate allows aligning all goroutines before firing
func (g *Gate) Open() {
    g.wg.Wait()    // Wait for all workers to be ready (connected)
    close(g.start) // Broadcast signal to fire all at once
}
```

### B. Last-Byte Mode (TCP Synchronization)
To avoid network jitter (latency) when establishing connections, this mode sends the entire HTTP request *except the last byte*. The server receives 99% of the request and keeps it waiting. When all threads are ready, Doppelganger sends only the last byte of each one, making processing almost instantaneous.

*From file `internal/engine/attack.go`:*
```go
// Send everything but the last byte
lastByteIndex := len(fullRequest) - 1
initialPart := fullRequest[:lastByteIndex]
lastByte := fullRequest[lastByteIndex:]

conn.Write(initialPart) // The server receives headers and almost all the body
gate.Ready()            // Wait for the other threads

// ... When everyone is ready ...
conn.Write(lastByte)    // Synchronized shot with minimal latency
```

### C. H2 Mode - Single Packet Attack
This is the most advanced method. It uses **HTTP/2 Multiplexing**. Instead of opening 50 TCP connections (which compete on the network), it opens **a single TCP connection** and packs 50 requests (streams) into a single packet (or continuous buffer). The server receives all requests at the same instant.

*From file `internal/engine/h2_attack.go`:*
```go
// Writes all headers (requests) to an in-memory buffer
for i := 0; i < cfg.Threads; i++ {
    // ... configure stream ...
    batchFramer.WriteHeaders(...) // Write to memory, not network
}

// FIRE! Send all requests in a single system call
// This minimizes network latency to 0 between requests.
conn.Write(buf.Bytes()) 
```

---

## 6. Future Improvements and Roadmap

Doppelganger development continues. The following are planned features to boost its effectiveness:

1.  **Automatic Success Detection (Smart Diffing):**
    *   Currently uses status code or manual regex (`-grep`). The idea is to implement a comparative analysis: if 50 responses are the same and 1 is different (length, keywords), that is the "winner" of the race and should be reported automatically.

2.  **Support for HTTP/1.1 Pipelining:**
    *   Similar to the H2 attack but for older servers that do not support HTTP/2 but do support Pipelining, allowing bursts of requests to be sent on a single socket.

3.  **Distributed Attack (Botnet Mode):**
    *   Coordinate multiple Doppelganger instances on different servers (AWS, DigitalOcean) to launch attacks from different IPs, avoiding IP-based rate-limits and increasing collision volume.

4.  **Time-Based Analysis:**
    *   Analyze server response times (microseconds). An increase in the response time of a specific request may indicate that the request successfully accessed the resource and locked the database, revealing the vulnerability even if the output does not change.
