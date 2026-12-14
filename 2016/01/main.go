package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

type User struct {
	posX         int
	posY         int
	hdg          int
	visited      map[string]int
	hasRevisited bool
}

func (u *User) getPosStr() string {
	return fmt.Sprintf("%d,%d", u.posX, u.posY)
}

func (u *User) step(steps int, dir string) {
	var taken int

	for taken < steps {
		taken++

		switch dir {
		case "N":
			u.posY++
		case "E":
			u.posX++
		case "S":
			u.posY--
		case "W":
			u.posX--
		}
		_, ok := u.visited[u.getPosStr()]
		if ok {
			u.hasRevisited = true
			break
		}
		u.visited[u.getPosStr()] += 1
	}
}

func (u *User) move(blocks int) {
	switch u.hdg {
	case 0:
		u.step(blocks, "N")
	case 90:
		u.step(blocks, "E")
	case 180:
		u.step(blocks, "S")
	case 270:
		u.step(blocks, "W")
	}
}

func (u *User) turn(direction string) {
	if direction == "R" {
		u.hdg += 90
	} else {
		u.hdg -= 90
	}

	if u.hdg == 360 {
		u.hdg = 0
	} else if u.hdg == -90 {
		u.hdg = 270
	}
}

func (u *User) cmd(cmd string) {
	amount, err := strconv.Atoi(cmd[1:])
	if err != nil {
		fmt.Printf("Cannot convert '%s': %w", cmd[1:], err)
	}
	u.turn(cmd[0:1])
	u.move(amount)
}

func evalPart1(body string) int { // return absolute distance
	var user User
	commands := strings.Split(body, ",")
	for _, command := range commands {
		user.cmd(strings.TrimSpace(command))
	}
	dist := math.Abs(float64(user.posX)) + math.Abs(float64(user.posY))
	return int(dist)
}

func evalPart2(body string) int {
	var user User
	user.visited = make(map[string]int)
	commands := strings.Split(body, ",")

	for _, command := range commands {
		user.cmd(strings.TrimSpace(command))
		if user.hasRevisited {
			break
		}
	}

	dist := math.Abs(float64(user.posX)) + math.Abs(float64(user.posY))
	return int(dist)
}

func main() {
	bytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatalf("os.ReadFile failed. %v", err)
	}
	body := string(bytes)

	// result1 := evalPart1(body)
	// fmt.Printf("Result 1: %d\n", result1)

	result2 := evalPart2(body)
	fmt.Printf("Result 2: %d\n", result2)
}
