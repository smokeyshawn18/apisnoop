package utils

import (
	"fmt"
	"os"
)

// PrintError prints error messages to STDERR
func PrintError(err error) {
    fmt.Fprintf(os.Stderr, "Error: %v\n", err)
}
