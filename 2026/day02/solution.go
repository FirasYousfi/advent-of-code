package main

import (
	"fmt"
	"os"
)

/*
robot has a program that moves it.
it follows a set of "waypoints" to move by.
The waypoints appear in a repeating pattern of six colors: red (r), orange (o), yellow (y), green (g), blue (b), and violet (v)

the track is "roygbv" repeating forever.
the program is the input we are given.
you move in the track based on the program.

let's say we have this track:
roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv...
 .
    .
	      .

input: obbvb; start at index 0 (r)
r->o 1
o->b 3
b->b 6
b->v 1
v->b 5
result is 1+3+6+1+5 = 16



part2:
same track: roygbvroygbvroygbv..... (roygbv pattern circularly forever)
but the goal is to:
- get the program, analyze its letters
- rearrange them for max distance
- return that dist.

always from one point to the other, the one with biggest distance (6) is the same color.
let's say we have program with this occurences
r: 3
o:1
b:1
given as obrrr
it is not optimal, the optimal supposing we start at r in the track:
- do all rs to get furthest distances while at r (6*3)
- go to next furthest existing and do the same. (next furthes when we move only forward is the one right behind)
and so on till we are back at r or all occ is 0 whatever is best :=)

*/

func Part1(input string) int {
	track := "roygbv"
	idx := 0 // the index in the track, always %6 to model the circular track
	res := 0
	for _, target := range input {
		res++ // if we are at target, we need to count 6 steps still
		for idx = (idx + 1) % 6; track[idx] != byte(target); idx = (idx + 1) % 6 {
			res++
		}
	}

	return res
}

func Part2(input string) int {
	occ := map[byte]int{}
	for i := range input {
		occ[input[i]]++
	}

	track := "roygbv"
	res := 6 * (occ['r'])
	stepsBack := 1
	for i := 5; i > 0; i-- {
		if occ[track[i]] > 0 {
			// add the distance from the letter we were in to this current one
			res += 6 - stepsBack
			// add the amounts we go again to same letter
			if occ[track[i]] > 1 {
				res += 6 * (occ[track[i]] - 1)
			}

			// for the next letter
			stepsBack = 1
		} else {
			stepsBack++
		}
	}

	return res
}

func main() {
	fmt.Println("test", Part2("vrvbvg")) // 16
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	inputStr := string(input)
	fmt.Println("part 1:", Part1(inputStr))
	fmt.Println("part 2:", Part2(inputStr))
}
