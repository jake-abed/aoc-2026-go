package day1

import (
	"os"
	"slices"
	"strings"
	"strconv"
)

func ParseInput() []string {
	data, err := os.ReadFile("./day1/input.txt")
	if err != nil {
		panic(err)
	}
	
	rawInput := string(data)

	parsed := strings.Split(rawInput, "\n")

	return parsed[0:len(parsed) - 1]
}

func Solve(input []string) (int64, int64) {
	idCount := make(map[string]int)

	for _, id := range input {
		idCount[id] += 1
	}

	pairs := [][2]int64{}

	for k, v := range idCount {
		id, _ := strconv.ParseInt(k, 10, 64)
		pairs = append(pairs, [2]int64{id, int64(v)})
	}

	slices.SortFunc(pairs, pairSortFn)

	part1Solution := pairs[0][0] * pairs[1][0] * pairs[2][0]
	pairsLength := len(pairs)
	part2Solution := pairs[pairsLength-3][0] * pairs[pairsLength-2][0] * pairs[pairsLength-1][0]

	return part1Solution, part2Solution
}

func pairSortFn(a [2]int64, b [2] int64) int {
	return int(b[1]) - int(a[1])
}
