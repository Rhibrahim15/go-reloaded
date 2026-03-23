package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// 1. Grab the exact files
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . sample.txt result.txt")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	lines := strings.Split(string(content), "\n")
	var finishedLines []string

	// We track if a single quote is currently "open" across the entire text
	quoteOpen := false

	for _, line := range lines {
		if line == "" {
			finishedLines = append(finishedLines, "")
			continue
		}

		words := strings.Fields(line)

		// ==========================================
		// PASS 1: Math, Casing, and Vowels
		// ==========================================
		for i := 0; i < len(words); i++ {
			
			// --- Basic Modifiers ---
			if words[i] == "(hex)" && i > 0 {
				dec, _ := strconv.ParseInt(words[i-1], 16, 64)
				words[i-1] = strconv.Itoa(int(dec))
				words = append(words[:i], words[i+1:]...)
				i--
			} else if words[i] == "(bin)" && i > 0 {
				dec, _ := strconv.ParseInt(words[i-1], 2, 64)
				words[i-1] = strconv.Itoa(int(dec))
				words = append(words[:i], words[i+1:]...)
				i--
			} else if words[i] == "(up)" && i > 0 {
				words[i-1] = strings.ToUpper(words[i-1])
				words = append(words[:i], words[i+1:]...)
				i--
			} else if words[i] == "(low)" && i > 0 {
				words[i-1] = strings.ToLower(words[i-1])
				words = append(words[:i], words[i+1:]...)
				i--
			} else if words[i] == "(cap)" && i > 0 {
				words[i-1] = capitalizeWord(words[i-1])
				words = append(words[:i], words[i+1:]...)
				i--

			// --- Numbered Modifiers ---
			} else if words[i] == "(cap," && i+1 < len(words) {
				n, _ := strconv.Atoi(words[i+1][:len(words[i+1])-1])
				start := i - n
				if start < 0 { start = 0 }
				for j := start; j < i; j++ {
					words[j] = capitalizeWord(words[j])
				}
				words = append(words[:i], words[i+2:]...)
				i--
			} else if words[i] == "(up," && i+1 < len(words) {
				n, _ := strconv.Atoi(words[i+1][:len(words[i+1])-1])
				start := i - n
				if start < 0 { start = 0 }
				for j := start; j < i; j++ {
					words[j] = strings.ToUpper(words[j])
				}
				words = append(words[:i], words[i+2:]...)
				i--
			} else if words[i] == "(low," && i+1 < len(words) {
				n, _ := strconv.Atoi(words[i+1][:len(words[i+1])-1])
				start := i - n
				if start < 0 { start = 0 }
				for j := start; j < i; j++ {
					words[j] = strings.ToLower(words[j])
				}
				words = append(words[:i], words[i+2:]...)
				i--
			}

			// --- The Vowel Rule (a/an) ---
			if (words[i] == "a" || words[i] == "A") && i+1 < len(words) {
				nextWord := words[i+1]
				if len(nextWord) > 0 {
					firstLetter := strings.ToLower(nextWord[:1])
					if strings.Contains("aeiouh", firstLetter) {
						if words[i] == "a" {
							words[i] = "an"
						} else {
							words[i] = "An"
						}
					}
				}
			}
		}

		// ==========================================
		// PASS 2: Punctuation and Quotes
		// ==========================================
		for i := 0; i < len(words); i++ {
			
			// 1. Punctuation: Loop pulling punctuation marks to the previous word
			// (Using a for-loop here handles multiple marks like "..." or "!?")
			for len(words[i]) > 0 && strings.Contains(".,!?:;", string(words[i])) && i > 0 {
				punc := string(words[i])
				words[i-1] += punc
				words[i] = words[i][1:]
			}
			
			// If pulling the punctuation left the word empty, delete the space
			if len(words[i]) == 0 {
				words = append(words[:i], words[i+1:]...)
				i--
				continue
			}

			// 2. The Single Quote Rule
			if words[i] == "'" {
				if !quoteOpen {
					// It's the first quote: Glue it to the NEXT word
					if i+1 < len(words) {
						words[i+1] = "'" + words[i+1]
						words = append(words[:i], words[i+1:]...)
						quoteOpen = true
						i-- // Step back so we don't skip
					}
				} else {
					// It's the closing quote: Glue it to the PREVIOUS word
					if i > 0 {
						words[i-1] = words[i-1] + "'"
						words = append(words[:i], words[i+1:]...)
						quoteOpen = false
						i-- // Step back
					}
				}
			}
		}

		// Glue the line back together
		processedLine := strings.Join(words, " ")
		finishedLines = append(finishedLines, processedLine)
	}

	// Add the final newline so the terminal % sign stays away
	finalOutput := strings.Join(finishedLines, "\n") + "\n"

	err = os.WriteFile(outputFile, []byte(finalOutput), 0644)
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}
	
	fmt.Println("Project go-reloaded completed successfully!")
}

// Our custom capitalization tool
func capitalizeWord(word string) string {
	if len(word) == 0 {
		return word
	}
	return strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
}