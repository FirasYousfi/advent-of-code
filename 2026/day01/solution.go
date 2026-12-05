package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

func Part1(input string) int {
	strs := strings.Split(input, "\n")
	m := map[string]int{}
	for _, s := range strs {
		m[s]++
	}

	top3 := make([]string, 0, 3)
	for s := range m {
		top3 = append(top3, s)
		if len(top3) > 3 {
			sort.Slice(top3, func(i, j int) bool {
				return m[top3[i]] < m[top3[j]]
			})
			top3 = top3[1:]
		}
	}

	res := 1
	for _, v := range top3 {
		intv, err := strconv.Atoi(v)
		if err != nil {
			panic(err)
		}
		res *= intv
	}

	return res
}

func Part2(input string) int {
	strs := strings.Split(input, "\n")
	m := map[string]int{}
	for _, s := range strs {
		m[s]++
	}

	top3 := make([]string, 0, 3)
	for s := range m {
		top3 = append(top3, s)
		if len(top3) > 3 {
			sort.Slice(top3, func(i, j int) bool {
				return m[top3[i]] < m[top3[j]]
			})
			top3 = top3[:3]
		}
	}

	res := 1
	for _, v := range top3 {
		intv, err := strconv.Atoi(v)
		if err != nil {
			panic(err)
		}
		res *= intv
	}

	return res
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
