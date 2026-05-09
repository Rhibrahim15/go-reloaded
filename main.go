package main

import (
	"errors"
	"go-reloaded/pipeline"
	"go-reloaded/utils"
	"os"
	"strings"
)

func main() {

	// Make sure both input and output files are provided.
	if len(os.Args) != 3 {
		err := errors.New("usage: go run . sample.txt result.txt")
		utils.LogErrors(err)
		return
	}

	inputFileName := os.Args[1]
	outputFileName := os.Args[2]

	data, err := os.ReadFile(inputFileName)

	if err != nil {
		utils.LogErrors(err)
		return
	}

	lines := strings.Split(string(data), "\n")

	// Process file line by line.
	for i := range lines {
		lines[i] = pipeline.ApplyTransformation(lines[i])
	}

	data = []byte(strings.Join(lines, "\n"))

	err = os.WriteFile(outputFileName, data, 0777)

	if err != nil {
		utils.LogErrors(err)
	}
}
