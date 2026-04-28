package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// helper func
func cap(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func main() {
	// guard
	if len(os.Args) != 3 {
		fmt.Println("error: go run . input.txt output.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	// proper error handling
	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("error reading file:", err)
		return
	}

	lines := strings.Split(string(content), "\n")
	var out []string

	for _, line := range lines {
		// reset per line (important)
		quoteOpen := false

		if line == "" {
			out = append(out, "")
			continue
		}

		// sanitizer
		line = strings.ReplaceAll(line, "(up,", "(up, ")
		line = strings.ReplaceAll(line, "(low,", "(low, ")
		line = strings.ReplaceAll(line, "(cap,", "(cap, ")

		words := strings.Fields(line)

		// pass1
		for i := 0; i < len(words); i++ {
			w := words[i]

			// FIXED precedence
			if (w == "(hex)" || w == "(bin)") && i > 0 {
				base := 16
				if w == "(bin)" {
					base = 2
				}
				val, err := strconv.ParseInt(words[i-1], base, 64)
				if err == nil {
					words[i-1] = strconv.Itoa(int(val))
				}
				words = append(words[:i], words[i+1:]...)
				i--

			} else if (w == "(up)" || w == "(low)" || w == "(cap)") && i > 0 {

				if w == "(up)" {
					words[i-1] = strings.ToUpper(words[i-1])
				}
				if w == "(low)" {
					words[i-1] = strings.ToLower(words[i-1])
				}
				if w == "(cap)" {
					words[i-1] = cap(words[i-1])
				}

				words = append(words[:i], words[i+1:]...)
				i--

			} else if (w == "(up," || w == "(low," || w == "(cap,") && i+1 < len(words) {

				numStr := strings.TrimSuffix(words[i+1], ")")
				n, err := strconv.Atoi(numStr)
				if err != nil {
					continue
				}

				start := i - n
				if start < 0 {
					start = 0
				}

				for j := start; j < i; j++ {
					switch w {
					case "(up,":
						words[j] = strings.ToUpper(words[j])
					case "(low,":
						words[j] = strings.ToLower(words[j])
					case "(cap,":
						words[j] = cap(words[j])
					}
				}

				words = append(words[:i], words[i+2:]...)
				i--

			} else if (w == "a" || w == "A") && i+1 < len(words) {
				if len(words[i+1]) > 0 && strings.Contains("aeiouAEIOU", string(words[i+1][0])) {
					words[i] += "n"
				}
			}
		}

		// pass2
		for i := 0; i < len(words); i++ {

			// fixed punctuation handling
			for len(words[i]) > 0 && strings.Contains(".,;:?!", string(words[i][0])) && i > 0 {
				words[i-1] += string(words[i][0])
				words[i] = words[i][1:]
			}

			// remove empty
			if words[i] == "" {
				words = append(words[:i], words[i+1:]...)
				i--
				continue
			}

			// quotes
			if words[i] == "'" {
				if !quoteOpen && i+1 < len(words) {
					words[i+1] = "'" + words[i+1]
					words = append(words[:i], words[i+1:]...)
					quoteOpen = true
					i--
				} else if quoteOpen && i > 0 {
					words[i-1] += "'"
					words = append(words[:i], words[i+1:]...)
					quoteOpen = false
					i--
				}
			}
		}

		out = append(out, strings.Join(words, " "))
	}

	// check write error
	err = os.WriteFile(outputFile, []byte(strings.Join(out, "\n")+"\n"), 0644)
	if err != nil {
		fmt.Println("error writing file:", err)
	}
}