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
		fmt.Println("error: provide a valid input")
		return s
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])

}

//main func

func main() {
	//gurd
	if len(os.Args) != 3 {
		fmt.Println("error: go run . input.txt output.txt")
		return
	}

	// readfile
	inputFile := os.Args[1]
	outputFile := os.Args[2]

	content, _ := os.ReadFile(inputFile)
	lines := strings.Split(string(content), "\n")

	//set new variable as slice of a string

	var out []string
	quoteOpen := false

	// main loop
	for _, line := range lines {
		if line == "" {
			out = append(out, "")
			continue
		}
		// The Input Sanitizer: Force a space after the comma
		line = strings.ReplaceAll(line, "(up,", "(up, ")
		line = strings.ReplaceAll(line, "(low,", "(low, ")
		line = strings.ReplaceAll(line, "(cap,", "(cap, ")

		
		words := strings.Fields(line)

		// pass1: math mod, casings mod, and vowels mod
		for i := 0; i < len(words); i++ {
			w := words[i]

			//math mod
			if w == "(hex)" || w == "(bin)" && i > 0 {
				base := 16
				if w == "(bin)" {
					base = 2
				}
				val, _ := strconv.ParseInt(words[i-1], base, 64)
				words[i-1] = strconv.Itoa(int(val))
				words = append(words[:i], words[i+1:]...)
				i--

				// basic casing mod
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

				//numbered mod
			} else if (w == "(up," || w == "(low," || w == "(cap,") && i+1 < len(words) {
				n, _ := strconv.Atoi(words[i+1][:len(words[i+1])-1])
				start := i - n
				if start < 0 {
					start = 0
				}

				for j := start; j < i; j++ {
					if w == "(up," {
						words[j] = strings.ToUpper(words[j])
					}
					if w == "(low," {
						words[j] = strings.ToLower(words[j])
					}
					if w == "(cap," {
						words[j] = cap(words[j])
					}
				}
				words = append(words[:i], words[i+2:]...)
				i--

				// the vowel hack
			} else if (w == "a" || w == "A") && i+1 < len(words) {
				if strings.Contains("aioueAIOUE", words[i+1][:1]) {
					words[i] += "n"
				}
			}
		}
		//pass2: punctuation, and quotes
		for i := 0; i < len(words); i++ {
			// pull func left
			for len(words[i]) > 0 && strings.Contains(".,;:?!", string(words[i])) && i > 0 {
				words[i-1] += string(words[i])
				words[i] = words[i][1:]
			}
			// delete empty words
			if words[i] == "" {
				words = append(words[:i], words[i+1:]...)
				i--
				continue
			}
			// single quote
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
		//glue line together
		out = append(out, strings.Join(words, " "))
	}
	//write out and print success
	os.WriteFile(outputFile, []byte(strings.Join(out, "\n")+"\n"), 0644)
}
