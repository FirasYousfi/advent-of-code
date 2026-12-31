package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

/*
Each line of text in the list represents a single barcode.
Barcodes can only have roygbv
some lines have '?' instead of one of those letters.

a printer takes a instructiuons string X like "rgb"
it contsts len(X) money.
it repeats the instruction until it matches a possible barcode


You have a list of barcodes, return the minimum cost for printer to generate them.
Each barcode is small enough, so we can try out every possible X based on the string we have by replacing the ? accordingly.


Part2:
same as part1, but one giant code instead of small codes each line.
So we cannot do it in the same waay as for each '?' execution is multiplied by 6.
so what we can do is for each cand length we check if it is possible.
because we can determine the single possible letter at each pos, as it should match all multiples of i due to the repeating nature.
*/

func Part1(input string) int {
	codes := strings.Split(input, "\n")

	// run recursion each time you get a '?'
	choices := "roygbv"
	var recurse func(code, cand string) int
	recurse = func(code, cand string) int {
		if isPossibl1(code, cand) {
			return len(cand)
		}

		idx := len(cand)
		if code[idx] != '?' {
			return recurse(code, cand+string(code[idx]))
		}
		res := len(code) + 1
		for i := range choices {
			res = min(res, recurse(code, cand+string(choices[i])))
		}

		return res
	}

	res := 0
	for _, code := range codes {
		res += recurse(code, "")
	}

	return res
}

func isPossibl1(code string, ins string) bool {
	n := len(ins)
	if n == 0 {
		return false
	}
	for i := range code {
		if code[i] != '?' && code[i] != ins[i%n] {
			return false
		}
	}

	return true
}

func Part2(input string) int {
	code := strings.ReplaceAll(input, "\n", "")
outerloop:
	for i := range code {
		// check if substring ending at i works
		cand := []byte(code[:i+1])
		n := len(cand)
		for j := range code {

			if code[j] == '?' { // always a match
				continue
			} else if cand[j%n] == '?' { // we are allowed one replacement in the current spot if cand has a ?, but ofc we make sure all next are same color with our same loop
				cand[j%n] = code[j]
			} else if cand[j%n] != code[j] { // mismatch with letters -> unfixable
				continue outerloop
			}
		}

		return n
	}

	return -1 // unreachable
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	inputStr := string(input)
	fmt.Println("part 1:", Part1(inputStr)) // 16 (3 + 2 + 5 + 4 + 1 + 1)
	fmt.Println("part 2:", Part2(inputStr))
}
