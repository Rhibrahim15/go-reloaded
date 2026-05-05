package transformer

import (
	"regexp"
	"strings"
)

func FixQuotes(s string) string {
	s = regexp.MustCompile(`(\w+)\s*'\s*(\w+)`).ReplaceAllString(s, `$1'$2`)
	s = regexp.MustCompile(`"\s*(.*?)\s*"`).ReplaceAllString(s, `"$1"`)
	s = regexp.MustCompile(`'\s*(.*?)\s*'`).ReplaceAllString(s, `'$1'`)
	return strings.Join(strings.Fields(s), " ")
}
