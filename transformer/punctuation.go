package transformer

import (
	"regexp"
	"strings"
)

func FixPunctuations(s string) string {
	s = regexp.MustCompile(`\s*([,!?:;!]+)\s*`).ReplaceAllString(s, `$1 `)
	s = regexp.MustCompile(`\s+([.,!?:;])`).ReplaceAllString(s, `$1`)
	return strings.Join(strings.Fields(s), " ")
}
