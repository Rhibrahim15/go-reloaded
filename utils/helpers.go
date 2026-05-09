package utils

import (
	"fmt"
)

// LogErrors prints errors to the terminal.
func LogErrors(err error) {
	fmt.Println(err)
}
