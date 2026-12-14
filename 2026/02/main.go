package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// Part 1 ----------------------------------------------------------------------
var pattern = []string{"r", "o", "y", "g", "b", "v"}

type Bot struct {
	Pos       int
	TotalDist int
}

func (b *Bot) advance() {
	b.TotalDist++
	b.Pos++
	if b.Pos > 5 {
		b.Pos = 0
	}
}

func (b *Bot) move(target string) {
	for {
		b.advance()
		if pattern[b.Pos] == target {
			break
		}
	}
}

func evalPart1(input string) {
	programs := strings.Split(strings.Trim(input, "\n"), "\n")

	for _, program := range programs {
		bot := Bot{Pos: 0, TotalDist: 0}
		for _, instruction := range program {
			bot.move(string(instruction))
		}
		fmt.Println("Dist:", bot.TotalDist)
	}
}

// Part 2 ----------------------------------------------------------------------
func evalPart2(input string) {
	programs := strings.Split(strings.Trim(input, "\n"), "\n")

	for _, program := range programs {
		bot := Bot{Pos: 0, TotalDist: 0}

	}

}

func main() {
	bytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatalf("os.ReadFile failed. %v", err)
	}
	body := string(bytes)

	evalPart1(body)
}
