package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run main.go <input_file> <output_file>")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	content, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading the file:", err)
		return
	}

	// STEP 3.5: The Data Pipeline
	// 1. Convert the raw file bytes into a string.
	rawText := string(content)

	// 2. Pass it through our processing engine.
	modifiedText := processText(rawText)

	// 3. Convert the finished string back into bytes so we can write it.
	finalBytes := []byte(modifiedText)

	// Write the finalBytes to the output
	err = os.WriteFile(outputFile, finalBytes, 0644)
	if err != nil {
		fmt.Println("Error writing to the output file:", err)
		return
	}

	fmt.Println("File processed and copied successfully!")
}

func processText(inputText string) string {
	// 1. Chop the text into a slice of words
	words := strings.Fields(inputText)

	// 2. Loop through every word using our index 'i'
	for i := 0; i < len(words); i++ {

		if words[i] == "(hex)" && i > 0 {

			decimalNumber, err := strconv.ParseInt(words[i-1], 16, 64)

			if err == nil {
				// 1. Replace the previous word with the new number
				words[i-1] = fmt.Sprint(decimalNumber)

				// 2. Delete the "(hex)" tag from the slice
				words = append(words[:i], words[i+1:]...)

				// 3. Step the index back by 1 so we don't skip the next word
				i--
			}
		} else if words[i] == "(bin)" && i > 0 {
			// we want to create the  binary number and err inside the bin room
			binaryNumber, err := strconv.ParseInt(words[i-1], 2, 64)
			if err == nil {
				// replace the previous word with the new binary number
				words[i-1] = fmt.Sprint(binaryNumber)
				// delete the "(bin)" tag from the slice
				words = append(words[:i], words[i+1:]...)
				// step the index back by 1 so that we dont skip the next word
				i--
			}
		} else if words[i] == "(up)" && i > 0 {
			// capitalize the previous word and override it
			words[i-1] = strings.ToUpper(words[i-1])
			// delete the "(up)" tag
			words = append(words[:i], words[i+1:]...)
			// step back by 1
			i--

		} else if words[i] == "(low)" && i > 0 {
			// lowerlize the previuos word and override it
			words[i-1] = strings.ToLower(words[i-1])
			// delete the "(low)" tag
			words = append(words[:i], words[i+1:]...)
			// step back by 1
			i--
		} else if words[i] == "(cap)" && i > 0 {
			// set the target word
			targetWord := words[i-1]
			//capatilize the first letter, lowerlize the rest
			words[i-1] = strings.ToUpper(string(targetWord[0])) + strings.ToLower(targetWord[1:])
			// delete the tag
			words = append(words[:i], words[i+1:]...)
			// step back
			i--

		}
	}
	// 4. Glue the slice back together into a single string and hand it back
	return strings.Join(words, " ")

}
