package transformer

import (
	"go-reloaded/utils"
	"strconv"
	"strings"
)

func ConvertBase(data string) string {

	words := strings.Fields(data)

	for i := 0; i < len(words); i++ {
		switch strings.ToLower(words[i]) {
		case "(hex)":
			if i <= 0 {
				words = words[1:]
			} else if i > 0 {
				number, err := strconv.ParseInt(words[i-1], 16, 64)
				if err != nil {
					utils.LogErrors(err)
				}

				words[i-1] = strconv.Itoa(int(number))
				words = append(words[:i], words[i+1:]...)
			}

		case "(bin)":
			if i <= 0 {
				words = words[1:]
			} else if i > 0 {
				number, err := strconv.ParseInt(words[i-1], 2, 64)
				if err != nil {
					utils.LogErrors(err)
				}
				words[i-1] = strconv.Itoa(int(number))
				words = append(words[:i], words[i+1:]...)
			}

		}

	}
	data = strings.Join(words, " ")
	return data
}
