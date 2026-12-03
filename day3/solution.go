package day3

import (
	"os"
	"strings"
)

func ParseInput() [][]rune {
	data, err := os.ReadFile("./day3/input.txt")
	if err != nil {
		panic(err)
	}
	
	rawInput := string(data)
	split := strings.Split(rawInput, "\n")
	split = split[0:len(split) - 1]

	parsed := [][]rune {}

	for _, line := range split {
		splitLine := []rune{}

		for _, c := range line {
			splitLine = append(splitLine, rune(c))
		}

		parsed = append(parsed, splitLine)
	}

	return parsed
}
