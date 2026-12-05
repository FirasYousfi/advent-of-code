package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func Part1(input string) int {
	rotations := strings.Split(input, "\n")
	pos := 50
	count := 0
	for _, r := range rotations {
		if len(r) == 0 {
			break // sometimes one empty line gets copied
		}
		nb, err := strconv.Atoi(r[1:])
		if err != nil {
			log.Fatal(err)
		}

		if r[0] == 'R' {
			pos += nb
		} else {
			pos -= nb
		}

		pos %= 100
		pos = (pos + 100) % 100 // to handle negative positions
		if pos == 0 {
			count++
		}
	}
	return count
}

func Part2(input string) int {
	rotations := strings.Split(input, "\n")
	pos := 50
	count := 0
	for _, r := range rotations {
		if len(r) == 0 {
			break // sometimes one empty line gets copied
		}
		nb, err := strconv.Atoi(r[1:])
		if err != nil {
			log.Fatal(err)
		}

		initial := pos
		if r[0] == 'R' {
			pos += nb
		} else {
			pos -= nb
		}
		if initial > 0 && pos <= 0 {
			count++ // handle cases where we cross the 0 position (initial:1, pos:-1)
		}
		count += abs(pos) / 100
		// but we need
		pos %= 100
		pos = (pos + 100) % 100 // to handle negative positions
	}
	return count
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	inputStr := string(input)
	fmt.Println("part 1:", Part1(inputStr))
	fmt.Println("part 2:", Part2(inputStr))
}
