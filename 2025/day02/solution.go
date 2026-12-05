package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func Part1(input string) int {
	// invalid id is in the format XX with X any sequence of IDs
	intervals := strings.Split(input, ",")
	res := 0
	for _, r := range intervals {
		lo, hi := getNumbers(r)
		for x := lo; x <= hi; x++ {
			if isBad(x) {
				res += x
			}
		}
	}
	return res
}

func Part2(input string) int {
	// invalid id is in the format XX with X any sequence of IDs
	intervals := strings.Split(input, ",")
	res := 0
	for _, r := range intervals {
		lo, hi := getNumbers(r)
		for x := lo; x <= hi; x++ {
			if isBadPart2(x) {
				res += x
			}
		}
	}
	return res
}

func getNumbers(r string) (int, int) {
	slice := strings.Split(r, "-")
	return toInt(slice[0]), toInt(slice[1])
}

func toInt(x string) int {
	v, err := strconv.Atoi(x)
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func isBad(x int) bool {
	str := strconv.Itoa(x)
	if len(str)%2 != 0 {
		return false
	}

	mid := len(str) / 2
	return str[:mid] == str[mid:]
}

func isBadPart2(x int) bool {
	str := strconv.Itoa(x)
	n := len(str)
	sq := int(math.Sqrt(float64(n)))
	check := func(d int) bool {
		if d == 1 { // edge case where whole string is a part
			return false
		}
		partLen := n / d
		for i := range str {
			if str[i%partLen] != str[i] {
				return false
			}
		}
		return true
	}
	for d := 1; d <= sq; d++ {
		if n%d == 0 && (check(d) || check(n/d)) {
			return true
		}
	}

	return false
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
