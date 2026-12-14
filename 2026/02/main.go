package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// Part 1 ----------------------------------------------------------------------
var pattern = []string{"r", "o", "y", "g", "b", "v"}

type Robot struct {
	Position      int
	TotalDistance int
}

func (r *Robot) advance() {
	r.TotalDistance++
	r.Position++
	if r.Position > 5 {
		r.Position = 0
	}
}

func (r *Robot) move(target string) {
	for {
		r.advance()
		if pattern[r.Position] == target {
			break
		}
	}
}

func evalPart1(input string) int {
	bot := Robot{Position: 0, TotalDistance: 0}
	cleanInput := strings.Trim(input, " ")
	programs := strings.Split(cleanInput, "\n")

	for _, program := range programs {
		for _, instruction := range program {
			bot.move(string(instruction))
		}
	}
	return bot.TotalDistance
}

// Part 2 ----------------------------------------------------------------------
func evalPart2(input string) int {

	return 0
}

func main() {
	bytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatalf("os.ReadFile failed. %v", err)
	}
	body := string(bytes)

	fmt.Println(evalPart1(body))
}
