package transformer

import (
	"go-reloaded/utils"
	"strconv"
	"strings"
)

// ConvertBase converts hexadecimal and binary numbers to decimal.
func ConvertBase(data string) string {

	words := strings.Fields(data)

	for i := 0; i < len(words); i++ {

		switch strings.ToLower(words[i]) {

		case "(hex)":

			// Convert previous hexadecimal number.
			if i > 0 {

				number, err := strconv.ParseInt(words[i-1], 16, 64)

				if err != nil {
					utils.LogErrors(err)
					continue
				}

				words[i-1] = strconv.Itoa(int(number))

				// Remove command after conversion.
				words = append(words[:i], words[i+1:]...)
				i--
			}

		case "(bin)":

			// Convert previous binary number.
			if i > 0 {

				number, err := strconv.ParseInt(words[i-1], 2, 64)

				if err != nil {
					utils.LogErrors(err)
					continue
				}

				words[i-1] = strconv.Itoa(int(number))

				words = append(words[:i], words[i+1:]...)
				i--
			}
		}
	}

	return strings.Join(words, " ")
}
