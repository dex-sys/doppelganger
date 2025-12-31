package utils

import (
	"fmt"
	"log"
)

// Debug prints a formatted message to stdout if verbose is true.
// It mimics a debug macro by checking the condition before printing.
func Debug(verbose bool, format string, args ...interface{}) {
	if verbose {
		prefix := "[DEBUG] "
		msg := fmt.Sprintf(format, args...)
		log.Println(prefix + msg)
	}
}
