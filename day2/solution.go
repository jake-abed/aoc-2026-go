package day2

import (
	"os"
	"strings"
)

func ParseInput() []rune {
	data, err := os.ReadFile("./day2/input.txt")
	if err != nil {
		panic(err)
	}

	trimmed := strings.TrimSpace(string(data))
	return []rune(trimmed)
}

func SolutionPart1(input []rune) int64 {
	sequence := []rune("roygbv")
	steps := 0
	position := 0

	for _, move := range input {
		for {
			position += 1
			steps += 1

			if position == len(sequence) {
				position = 0
			}

			if sequence[position] == move {
				break
			}
		}
	}

	return int64(steps)
}
