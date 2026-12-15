package main

import (
	"fmt"
	"os"
	"strings"
)

/*
we have a grid, with trees (#) and ground(.)
a square is 4 trees aligned in the grid in this way:
..#.#.
......
..#.#.
count how many squares there are

one way to do this:
- consider each "#" as a top left corner
- for each possible size check if you can form a square
*/

func Part1(input string) int {
	grid := strings.Split(input, "\n")
	m, n := len(grid), len(grid[0])
	count := 0
	for i := range m {
		for j := range n {
			if grid[i][j] != '#' {
				continue
			}
			// check each possible size
			for k := 1; i+k < m && j+k < n; k++ {
				if grid[i][j+k] == '#' && grid[i+k][j] == '#' && grid[i+k][j+k] == '#' {
					count++
				}
			}
		}
	}

	return count
}

func Part2(input string) int {
	grid := strings.Split(input, "\n")
	m, n := len(grid), len(grid[0])
	count := 0
	for i := range m {
		for j := range n {
			if grid[i][j] != '#' {
				continue
			}
			// check each possible size
			for dx := 1; dx <= n-1; dx++ {
				for dy := -(m - 1); dy <= m-1; dy++ {
					// the 3 other corners for a rotated array can be simply deduced from any drawing of a tilted example
					nextR1, nextC1 := i+dy, j+dx
					nextR2, nextC2 := nextR1+dx, nextC1-dy
					nextR3, nextC3 := nextR2-dy, nextC2-dx

					// skip when a corner is above row i: i,j is not the uppermost corner
					if min(nextR1, nextR2, nextR3) < i {
						continue
					}

					if anyOutOfRange(m, n, nextR1, nextC1, nextR2, nextC2, nextR3, nextC3) {
						continue
					}
					if grid[nextR1][nextC1] == '#' && grid[nextR2][nextC2] == '#' && grid[nextR3][nextC3] == '#' {
						count++
					}
				}
			}
		}
	}

	return count
}

func anyOutOfRange(m, n, r1, c1, r2, c2, r3, c3 int) bool {
	for _, r := range []int{r1, r2, r3} {
		if r < 0 || r >= m {
			return true
		}
	}
	for _, c := range []int{c1, c2, c3} {
		if c < 0 || c >= n {
			return true
		}
	}
	return false
}

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	inputStr := string(b)
	fmt.Println("part1: ", Part1(inputStr))
	fmt.Println("part2: ", Part2(inputStr))
}
