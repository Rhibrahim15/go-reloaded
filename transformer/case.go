package transformer

import (
	"strconv"
	"strings"
)

// TransformCase handles (up), (low), (cap)
// and their numbered versions like (up, 2).
func TransformCase(data string) string {

	// Add missing spaces after commas inside commands.
	data = strings.ReplaceAll(data, "(cap,", "(cap, ")
	data = strings.ReplaceAll(data, "(up,", "(up, ")
	data = strings.ReplaceAll(data, "(low,", "(low, ")

	words := strings.Fields(data)

	for i := 0; i < len(words); i++ {

		switch strings.ToLower(words[i]) {

		case "(cap)":

			// Capitalize the previous word.
			if i > 0 {
				words[i-1] =
					strings.ToUpper(words[i-1][:1]) +
						strings.ToLower(words[i-1][1:])
			}

			// Remove the command after applying it.
			words = append(words[:i], words[i+1:]...)
			i--

		case "(up)":

			// Convert previous word to uppercase.
			if i > 0 {
				words[i-1] = strings.ToUpper(words[i-1])
			}

			words = append(words[:i], words[i+1:]...)
			i--

		case "(low)":

			// Convert previous word to lowercase.
			if i > 0 {
				words[i-1] = strings.ToLower(words[i-1])
			}

			words = append(words[:i], words[i+1:]...)
			i--

		case "(cap,":

			// Handle commands like (cap, 2)
			if i+1 < len(words) &&
				strings.Contains(words[i+1], ")") &&
				len(words[i+1]) > 1 {

				Number, err := strconv.Atoi(
					words[i+1][:strings.Index(words[i+1], ")")],
				)

				if err != nil {
					continue
				}

				if i >= Number && Number > 0 {

					lastWords := words[i-Number : i]

					for j := range lastWords {
						lastWords[j] =
							strings.ToUpper(lastWords[j][:1]) +
								strings.ToLower(lastWords[j][1:])
					}

					remainingWords := words[i+2:]

					words = append(words[:i-Number], lastWords...)
					words = append(words, remainingWords...)

					i = i - 2
				}
			}

		case "(up,":

			// Handle commands like (up, 3)
			if i+1 < len(words) &&
				strings.Contains(words[i+1], ")") &&
				len(words[i+1]) > 1 {

				Number, err := strconv.Atoi(
					words[i+1][:strings.Index(words[i+1], ")")],
				)

				if err != nil {
					continue
				}

				if i >= Number && Number > 0 {

					lastWords := words[i-Number : i]

					for j := range lastWords {
						lastWords[j] = strings.ToUpper(lastWords[j])
					}

					remainingWords := words[i+2:]

					words = append(words[:i-Number], lastWords...)
					words = append(words, remainingWords...)

					i = i - 2
				}
			}

		case "(low,":

			// Handle commands like (low, 2)
			if i+1 < len(words) &&
				strings.Contains(words[i+1], ")") &&
				len(words[i+1]) > 1 {

				Number, err := strconv.Atoi(
					words[i+1][:strings.Index(words[i+1], ")")],
				)

				if err != nil {
					continue
				}

				if i >= Number && Number > 0 {

					lastWords := words[i-Number : i]

					for j := range lastWords {
						lastWords[j] = strings.ToLower(lastWords[j])
					}

					remainingWords := words[i+2:]

					words = append(words[:i-Number], lastWords...)
					words = append(words, remainingWords...)

					i = i - 2
				}
			}
		}
	}

	return strings.Join(words, " ")
}
