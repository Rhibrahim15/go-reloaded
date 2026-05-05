package transformer

import (
	"strconv"
	"strings"
)

func TransformCase(data string) string {
	data = strings.ReplaceAll(data, "(cap,", "(cap, ")
	data = strings.ReplaceAll(data, "(up,", "(up, ")
	data = strings.ReplaceAll(data, "(low,", "(low, ")

	words := strings.Fields(data)

	for i := 0; i < len(words); i++ {
		switch strings.ToLower(words[i]) {
		case "(cap)":
			words[i-1] = strings.ToUpper(words[i-1][:1]) + strings.ToLower(words[i-1][1:])
			words = append(words[:i], words[i+1:]...)

		case "(up)":
			words[i-1] = strings.ToUpper(words[i-1])
			words = append(words[:i], words[i+1:]...)

		case "(low)":
			words[i-1] = strings.ToLower(words[i-1])
			words = append(words[:i], words[i+1:]...)

		case "(cap,":
			if i+1 < len(words) && strings.Contains(words[i+1], ")") && len(words[i+1]) > 1 {
				Number, _ := strconv.Atoi(words[i+1][:strings.Index(words[i+1], ")")])
				if i > Number {
					lastWords := words[i-Number : i]
					for i := range lastWords {
						lastWords[i] = strings.ToUpper(lastWords[i][:1]) + strings.ToLower(lastWords[i][1:])
					}
					remainingWords := words[i+2:]
					words = append(words[:i-Number], lastWords...)
					words = append(words, remainingWords...)
				}

			}

		case "(up,":
			if i+1 < len(words) && strings.Contains(words[i+1], ")") && len(words[i+1]) > 1 {
				Number, _ := strconv.Atoi(words[i+1][:strings.Index(words[i+1], ")")])
				if i > Number {
					lastWords := words[i-Number : i]
					for i := range lastWords {
						lastWords[i] = strings.ToUpper(lastWords[i])
					}
					remainingWords := words[i+2:]
					words = append(words[:i-Number], lastWords...)
					words = append(words, remainingWords...)
				}
			}

		case "(low,":
			if i+1 < len(words) && strings.Contains(words[i+1], ")") && len(words[i+1]) > 1 {
				Number, _ := strconv.Atoi(words[i+1][:strings.Index(words[i+1], ")")])
				if i > Number {
					lastWords := words[i-Number : i]
					for i := range lastWords {
						lastWords[i] = strings.ToLower(lastWords[i])
					}
					remainingWords := words[i+2:]
					words = append(words[:i-Number], lastWords...)
					words = append(words, remainingWords...)
				}

			}

		}

	}

	return strings.Join(words, " ")
}
