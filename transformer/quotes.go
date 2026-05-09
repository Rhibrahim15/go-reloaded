package transformer

import (
	"regexp"
	"strings"
)

// FixQuotes removes extra spaces inside quotes.
func FixQuotes(s string) string {

	// Fix apostrophes between words.
	s = regexp.MustCompile(`(\w+)\s*'\s*(\w+)`).
		ReplaceAllString(s, `$1'$2`)

	// Fix double quotes spacing.
	s = regexp.MustCompile(`"\s*(.*?)\s*"`).
		ReplaceAllString(s, `"$1"`)

	// Fix single quotes spacing.
	s = regexp.MustCompile(`'\s*(.*?)\s*'`).
		ReplaceAllString(s, `'$1'`)

	return strings.Join(strings.Fields(s), " ")
}
