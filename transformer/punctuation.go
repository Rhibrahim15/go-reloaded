package transformer

import (
	"regexp"
	"strings"
)

// FixPunctuations removes unwanted spaces around punctuation.
func FixPunctuations(s string) string {

	// Remove spaces before punctuation
	// and keep one space after.
	s = regexp.MustCompile(`\s*([,!?:;!]+)\s*`).
		ReplaceAllString(s, `$1 `)

	// Remove spaces before dots and commas.
	s = regexp.MustCompile(`\s+([.,!?:;])`).
		ReplaceAllString(s, `$1`)

	return strings.Join(strings.Fields(s), " ")
}
