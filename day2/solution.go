package day2

import (
	"os"
	"slices"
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

func Solve(input []rune) (int, int) {
	sequence := []rune("roygbv")
	part1Steps := 0
	position := 0

	for _, move := range input {
		for {
			position += 1
			part1Steps += 1

			if position == len(sequence) {
				position = 0
			}

			if sequence[position] == move {
				break
			}
		}
	}

	part2Steps := 0
	position = 0
	slices.SortFunc(input, sortSequence)

	for _, move := range input {
		for {
			position += 1
			part2Steps += 1

			if position == len(sequence) {
				position = 0
			}

			if sequence[position] == move {
				break
			}
		}
	}

	return part1Steps, part2Steps
}

func sortSequence(a rune, b rune) int {
	return getPosValue(b) - getPosValue(a)
}

func getPosValue(a rune) int {
	switch a {
	case 'r':
		return 6
	case 'v':
		return 5
	case 'b':
		return 4
	case 'g':
		return 3
	case 'y':
		return 2
	case 'o':
		return 1
	default:
		return 0
	}
}
