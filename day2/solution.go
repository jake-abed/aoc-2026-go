package day2

import (
	"os"
	"strings"
)

func ParseInput() []string {
	data, err := os.ReadFile("./day2/input.txt")
	if err != nil {
		panic(err)
	}
	
	rawInput := string(data)

	parsed := strings.Split(rawInput, "\n")

	return parsed[0:len(parsed) - 1]
}
