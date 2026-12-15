package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"time"
)

//go:embed input.txt
var rawInput string

type testCase struct {
	input string
	want  any
}

var tests = [2][]testCase{
	{ // Part 1
		{input: `
#...#
.....
.....
.....
#...#`, want: 1},
		{input: `
#.###
.##.#
##.##
.#.#.
.##.#`, want: 1},
		{input: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, want: 2},
		{input: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, want: 2},
		{input: `
#.#.#
.....
#.#.#
.....
#.#.#`, want: 5},
		{input: `
#####
#####
#####
#####
#####`, want: 30},
	},
	{ // Part 2
		// {input: `...`, want: 0},
	},
}

func prep(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimSpace(s)
}

// Part 1 ----------------------------------------------------------------------

func mapAllTrees(lines []string) (map[int][]int, int) {
	tm := make(map[int][]int)
	for y, line := range lines {
		for x, r := range line {
			if r == '#' {
				tm[y] = append(tm[y], x)
			}
		}
	}
	return tm, len(lines[0])
}

func countSquares(tm map[int][]int, size int) (count int) {
	for y := 0; y < size-1; y++ {
		topRow := tm[y]
		if topRow == nil {
			continue
		}
		for i := 0; i < len(topRow); i++ {
			for j := i + 1; j < len(topRow); j++ {
				size := topRow[j] - topRow[i]
				botRow := tm[y+size]
				if botRow == nil {
					continue
				}
				if squareIsValid(topRow[j], topRow[i], botRow) {
					count++
				}
			}
		}
	}
	return count
}

func squareIsValid(a, b int, bottomRow []int) bool {
	if !slices.Contains(bottomRow, a) || !slices.Contains(bottomRow, b) {
		return false
	}
	return true
}

func cleanAndSplit(input string) []string {
	return strings.Split(strings.TrimSpace(input), "\n")
}

func part1(input string) any {
	trees, gridSize := mapAllTrees(cleanAndSplit(input))
	return countSquares(trees, gridSize)
}

// Part 2 ----------------------------------------------------------------------

func part2(input string) any {
	return 0
}

var parts = [2]func(string) any{part1, part2}

func runTests(part int) bool {
	cases := tests[part-1]
	solve := parts[part-1]

	if len(cases) == 0 {
		fmt.Printf("Part %d tests: none defined\n", part)
		return true
	}

	passed := 0
	for i, tc := range cases {
		got := solve(prep(tc.input))
		if fmt.Sprint(got) == fmt.Sprint(tc.want) {
			passed++
		} else {
			fmt.Printf("\tcase %d: got %v, want %v\n", i, got, tc.want)
		}
	}
	fmt.Printf("Part %d tests: %d/%d passed\n", part, passed, len(cases))
	return passed == len(cases)
}

func main() {
	input := prep(rawInput)

	for part := 1; part <= 2; part++ {
		if !runTests(part) {
			fmt.Printf("Part %d: tests failed, skipping real input\n\n", part)
			continue
		}
		start := time.Now()
		answer := parts[part-1](input)
		elapsed := time.Since(start).Round(time.Microsecond)
		fmt.Printf("[ Part %d: %v ]  (%s)\n\n", part, answer, elapsed)
	}
}
