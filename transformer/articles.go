package transformer

import "strings"

// FixArticles changes "a" to "an" when needed and vice versa.
func FixArticles(data string) string {
	var vowels = "aiouehAIOUEH"

	words := strings.Fields(data)

	for i := 0; i < len(words); i++ {

		// Make sure there is a next word to check.
		if i+1 < len(words) {

			switch words[i] {

			case "A":
				if strings.ContainsAny(words[i+1][:1], vowels) {
					words[i] = "An"
				}

			case "a":
				if strings.ContainsAny(words[i+1][:1], vowels) {
					words[i] = "an"
				}

			case "An":
				if !strings.ContainsAny(words[i+1][:1], vowels) {
					words[i] = "A"
				}

			case "an":
				if !strings.ContainsAny(words[i+1][:1], vowels) {
					words[i] = "a"
				}
			}
		}
	}

	return strings.Join(words, " ")
}
