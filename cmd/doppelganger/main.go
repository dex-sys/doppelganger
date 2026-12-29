package main

import (
	"doppelganger/config"
	"doppelganger/internal/engine"
	"doppelganger/internal/requester"
	"doppelganger/internal/utils"
	"flag"
	"fmt"
	"os"
)

func main() {
	// Banner printing logic to avoid duplication
	bannerPrinted := false
	printBanner := func(out *os.File) {
		if !bannerPrinted {
			fmt.Fprint(out, utils.Banner)
			bannerPrinted = true
		}
	}

	// Print Banner on startup (Stdout)
	printBanner(os.Stdout)

	// --- Objective Configuration ---
	urlPtr := flag.String("url", "", "[Required] URL of the target endpoint.")
	methodPtr := flag.String("method", "POST", "HTTP verb to use (GET, POST, PUT, etc).")
	reqFilePtr := flag.String("req", "", "Load RAW request from a file (overrides url/method).")

	// --- Attack Configuration ---
	threadsPtr := flag.Int("threads", 20, "Concurrency level (number of threads).")
	attackTypePtr := flag.String("attack", "flood", "Attack mode: 'flood', 'lastbyte', 'h2' or 'pipeline'.")
	repeatPtr := flag.Int("repeat", 1, "Number of times to repeat the attack.")
	delayPtr := flag.Int("delay", 0, "Delay between repeats in milliseconds.")
	warmUpPtr := flag.Bool("warmup", false, "Send pre-flight requests to warm up the server.")
	grepPtr := flag.String("grep", "", "Regex to extract data from response (e.g. \"token=(.*)\"). Detects collisions.")
	payloadPtr := flag.String("payload", "", "Request body.")
	headersPtr := flag.String("headers", "", "Extra headers (Key:Value).")

	// --- Network and Debugging ---
	proxyPtr := flag.String("proxy", "", "Proxy URL (e.g. http://127.0.0.1:8080 for Burp).")
	timeoutPtr := flag.Int("timeout", 10, "Connection timeout in seconds.")
	insecurePtr := flag.Bool("k", false, "Ignore SSL/TLS certificate validation.")

	// --- Analysis and Filters ---
	verbosePtr := flag.Bool("v", false, "Verbose mode: shows details of all requests.")
	matchSizePtr := flag.Int("match-size", -1, "Show only responses with this size in bytes.")
	matchStatusPtr := flag.Int("match-status", -1, "Show only responses with this status code.")
	autoPtr := flag.Bool("auto", true, "Automatic success detection: cluster responses and flag outliers (smart diffing).")
	timingPtr := flag.Bool("timing", true, "Time-based analysis: report latency stats and flag slow outliers (weak heuristic).")

	// Customize help message
	flag.Usage = func() {
		// If banner hasn't been printed yet (which it has at start, but just in case logic changes)
		// Or if we specifically want it in stderr for help, even if it was on stdout?
		// If we print to stdout at start, and now we are printing help to stderr.
		// If user reads both on console, they see duplicate.
		// So checking bannerPrinted is correct to avoid visual duplication on console.
		printBanner(os.Stderr)

		fmt.Fprintf(os.Stderr, "\n Race Condition Automator - By Azazxl\n")
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n Options:\n", os.Args[0])
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExample:\n  %s -url http://target.com/api/buy -attack lastbyte -threads 50 -proxy http://127.0.0.1:8080\n", os.Args[0])
	}

	flag.Parse()

	// Create Config struct
	cfg := &config.Config{
		URL:          *urlPtr,
		Method:       *methodPtr,
		ReqFile:      *reqFilePtr,
		Threads:      *threadsPtr,
		AttackType:   *attackTypePtr,
		Payload:      *payloadPtr,
		Headers:      *headersPtr,
		Proxy:        *proxyPtr,
		Timeout:      *timeoutPtr,
		Insecure:     *insecurePtr,
		Verbose:      *verbosePtr,
		MatchSize:    *matchSizePtr,
		MatchStatus:  *matchStatusPtr,
		Repeat:       *repeatPtr,
		Delay:        *delayPtr,
		WarmUp:       *warmUpPtr,
		Grep:         *grepPtr,
		AutoDetect:   *autoPtr,
		TimeAnalysis: *timingPtr,
	}

	// Parse request file first (if provided) so that validation runs against
	// the fully populated config (URL, method, etc. come from the raw request).
	if cfg.ReqFile != "" {
		if err := requester.LoadRequest(cfg); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		fmt.Printf("Error: %v\n", err)
		flag.Usage()
		os.Exit(1)
	}

	fmt.Printf("Starting attack on: %s (Threads: %d, Proxy: %s)\n", cfg.URL, cfg.Threads, cfg.Proxy)
	utils.Debug(cfg.Verbose, "Configuration loaded: %+v", cfg)

	requester.PrintRequest(cfg)

	engine.Start(cfg)
}
