package config

import (
	"fmt"
	"regexp"
	"strings"
)

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	if c.URL == "" && c.ReqFile == "" {
		return fmt.Errorf("you must specify a --url or a --req file")
	}

	if c.Threads <= 0 {
		return fmt.Errorf("threads must be greater than 0")
	}

	if c.Timeout <= 0 {
		return fmt.Errorf("timeout must be greater than 0")
	}

	if c.AttackType != "flood" && c.AttackType != "lastbyte" && c.AttackType != "h2" && c.AttackType != "pipeline" {
		return fmt.Errorf("invalid attack type: %s (must be 'flood', 'lastbyte', 'h2', or 'pipeline')", c.AttackType)
	}

	if c.Repeat < 1 {
		return fmt.Errorf("repeat must be at least 1")
	}
	if c.Delay < 0 {
		return fmt.Errorf("delay must be non-negative")
	}

	if c.Grep != "" {
		_, err := regexp.Compile(c.Grep)
		if err != nil {
			return fmt.Errorf("invalid grep regex: %v", err)
		}
	}

	validMethods := map[string]bool{
		"GET":     true,
		"POST":    true,
		"PUT":     true,
		"DELETE":  true,
		"PATCH":   true,
		"HEAD":    true,
		"OPTIONS": true,
	}

	if !validMethods[strings.ToUpper(c.Method)] && c.ReqFile == "" {
		return fmt.Errorf("invalid HTTP method: %s", c.Method)
	}

	return nil
}
