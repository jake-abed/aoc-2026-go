package day3

import (
	"os"
	"strings"
)

const tree = '#'

func ParseInput() [][]rune {
	data, err := os.ReadFile("./day3/input.txt")
	if err != nil {
		panic(err)
	}

	rawInput := string(data)
	split := strings.Split(rawInput, "\n")
	split = split[0 : len(split)-1]

	parsed := [][]rune{}

	for _, line := range split {
		splitLine := []rune{}

		for _, c := range line {
			splitLine = append(splitLine, rune(c))
		}

		parsed = append(parsed, splitLine)
	}

	return parsed
}

func Solve(input [][]rune) (int, int) {
	forestWidth := len(input[0])
	forestHeight := len(input)

	squaresFound := 0

	for i := 0; i < forestHeight-1; i++ {
		for j := 0; j < forestWidth-1; j++ {
			if input[i][j] != tree {
				continue
			}

			for scanLength := 1; scanLength < forestWidth-j && scanLength < forestHeight-i; scanLength++ {
				if input[i][j+scanLength] == tree && input[i+scanLength][j] == tree && input[i+scanLength][j+scanLength] == tree {
					squaresFound++
				}
			}
		}
	}

	return squaresFound, 0
}
