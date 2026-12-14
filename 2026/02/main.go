package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed input.txt
var rawInput string
var puzzleInput = strings.Trim(rawInput, "\n")

var testInputs = [][]string{
	{"obbvb", "roygbv", "vbgyor", "vvvvvv"},
	{"rybryb", "vrvbvg", "groovyyoyo", "roygbvroygbvroygbv"},
}

var testAnswers = [][]int{
	{16, 11, 30, 35},
	{32, 33, 55, 103},
}

// Part 1 ----------------------------------------------------------------------
const SIZE = 6

var pattern = []string{"r", "o", "y", "g", "b", "v"}

type Bot struct {
	Position  int
	TotalDist int
}

func (b *Bot) Reset() {
	b.Position, b.TotalDist = 0, 0
}

func (b *Bot) RunProgram(input string) int {
	b.Reset()
	for _, rune := range input {
		b.MoveUntilTarget(string(rune))
	}
	return bot.TotalDist
}

func (b *Bot) Advance(steps int) {
	b.TotalDist += steps
	if steps+b.Position >= SIZE {
		b.Position = steps + b.Position - SIZE
		return
	}
	b.Position = steps + b.Position
}

func (b *Bot) MoveUntilTarget(target string) {
	targetIdx := slices.Index(pattern, target)
	if targetIdx > b.Position {
		diff := targetIdx - b.Position
		b.Advance(diff)
	} else if targetIdx < b.Position {
		b.Advance(SIZE - b.Position + targetIdx)
	} else {
		b.Advance(SIZE)
	}
}

var bot = Bot{Position: 0, TotalDist: 0}

func EvalPart1(input string) int {
	return bot.RunProgram(input)
}

var inverse = []string{"r", "v", "b", "g", "y", "o"}

func EvalPart2(input string) int {
	newProgram := ""
	for _, char := range inverse {
		for _, rune := range input {
			if string(rune) == char {
				newProgram += char
			}
		}
	}
	return bot.RunProgram(newProgram)
}

var evalFuncs = []func(string) int{EvalPart1, EvalPart2}

func Test(part int) {
	idx := part - 1
	fmt.Printf("Test %d\n", part)
	passed := "  Passed: "

	testInputs := testInputs[idx]
	answers := testAnswers[idx]
	evalFunc := evalFuncs[idx]

	for i, input := range testInputs {
		result := evalFunc(input)
		if result != answers[i] {
			fmt.Printf("  Fail %d: got %d, want %d\n", i, result, answers[i])
		} else {
			passed += fmt.Sprintf("%d ", i)
		}
	}
	fmt.Println(passed)
}

func main() {
	Test(1)
	fmt.Println("Part 1:", EvalPart1(puzzleInput))

	Test(2)
	fmt.Println("Part 2:", EvalPart2(puzzleInput))
}
