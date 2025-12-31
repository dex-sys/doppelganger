package requester

import (
	"fmt"
	"strings"

	"doppelganger/config"
	"doppelganger/internal/utils"
)

// PrintRequest prints the parsed request details to stdout.
func PrintRequest(cfg *config.Config) {
	utils.Debug(cfg.Verbose, "Printing Request:")
	fmt.Printf("%s %s HTTP/1.1\n", cfg.Method, cfg.URL)

	if cfg.Headers != "" {
		fmt.Println(strings.TrimSpace(cfg.Headers))
	}

	fmt.Println()
	if cfg.Payload != "" {
		fmt.Println(cfg.Payload)
	}
}
