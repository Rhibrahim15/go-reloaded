package transformer

import (
	"fmt"
	"strings"
)

func TransformCase(data string) string {
	data = strings.ReplaceAll(data, "(cap,", "(cap, ")
	data = strings.ReplaceAll(data, "(up,", "(up, ")
	data = strings.ReplaceAll(data, "(low,", "(low, ")

	words := strings.Fields(data)
	fmt.Println(words)

	for i := 0; i < len(words); i++ {
		if i+1 < len(words) && words[i] == "(cap," && strings.Contains(words[i+1], ")") {
		
		}
	}

	return data
}
