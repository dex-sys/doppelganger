package utils

import (
	"fmt"
	"log"
)

func Debug(verbose bool, format string, args ...interface{}) {
	if verbose {
		prefix := "[DEBUG] "
		msg := fmt.Sprintf(format, args...)
		log.Println(prefix + msg)
	}
}
