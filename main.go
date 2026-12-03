package main

import "github.com/jake-abed/aoc-2026/day1"
import "github.com/jake-abed/aoc-2026/day2"
import "github.com/jake-abed/aoc-2026/day3"

import "fmt"

func main() {
	day1Part1, day1Part2 := day1.Solve(day1.ParseInput())

	fmt.Println(day1Part1, day1Part2)

	day2Part1, day2Part2 := day2.Solve(day2.ParseInput())

	fmt.Println(day2Part1, day2Part2)

	day3Part1, day3Part2 := day3.Solve(day3.ParseInput())

	fmt.Println(day3Part1, day3Part2)
}
