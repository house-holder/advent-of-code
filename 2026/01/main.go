package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

// Part 1 ----------------------------------------------------------------------
func toInt(numStr string) int {
	numInt, err := strconv.Atoi(numStr)
	if err != nil {
		log.Fatal(err)
	}
	return numInt
}

func evalPart1(input string) int {
	allIDs := make(map[int]int)
	for _, strID := range strings.Split(input, "\n") {
		if strID == "" {
			continue
		}
		allIDs[toInt(strID)]++
	}
	keys := slices.SortedFunc(maps.Keys(allIDs), func(a, b int) int {
		return cmp.Compare(allIDs[b], allIDs[a])
	})
	solution := 1
	for i := range 3 {
		solution *= keys[i]
	}
	return solution
}

// Part 2 ----------------------------------------------------------------------

func evalPart2(input string) int {
	allIDs := make(map[int]int)
	for _, strID := range strings.Split(input, "\n") {
		if strID == "" {
			continue
		}
		allIDs[toInt(strID)]++
	}
	keys := slices.SortedFunc(maps.Keys(allIDs), func(a, b int) int {
		return cmp.Compare(allIDs[a], allIDs[b])
	})
	solution := 1
	for i := range 3 {
		solution *= keys[i]
	}
	return solution
}

func main() {
	bytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatalf("os.ReadFile failed. %v", err)
	}
	body := string(bytes)

	fmt.Println("Part 1:", evalPart1(body))
	fmt.Println("Part 2:", evalPart2(body))
}
