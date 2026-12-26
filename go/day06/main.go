package main

import (
	"advent-of-code-2026/internal/aoc"
	"fmt"
	"os"
)

/*
More about the puzzle.
The data structure that we are working with is a large square grid of lights. The lights on the grid are connected orthogonally.
The input is in the form of how each number is connected to other numbers.
*/

func part1(c []Connection) int {
	/* For this one, we just need to find out what is the value in the middle of
	the grid from the input*/
	grid, err := GridFromConnection(c)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to convert to grid: %v\n", err)
		return 0
	}
	middle := (grid.Len() / 2)
	return grid.Get(middle, middle)
}

var part2Anchors map[int][2]int = map[int][2]int{
	1: {47, 30},
	2: {29, 59},
	3: {56, 35},
}

// helper function that returns a random translation from the anchor and grid
func pickTranslation(anchors map[int][2]int, grid Grid) ([2]int, bool) {
	for k, v := range anchors {
		gridCoord, ok := grid.FindCoord(k)
		if !ok {
			var zero [2]int
			return zero, false
		}
		translation := [2]int{
			v[0] - gridCoord[0],
			v[1] - gridCoord[1],
		}

		return translation, true
	}
	var zero [2]int
	return zero, false
}

// helper function that returns a random translation from the anchor and grid
func isValidTranslation(anchors map[int][2]int, grid Grid, translation [2]int) bool {
	for k, v := range anchors {
		gridCoord, ok := grid.FindCoord(k)
		if !ok {

			return false
		}
		translated := [2]int{
			gridCoord[0] + translation[0],
			gridCoord[1] + translation[1],
		}
		if v != translated {

			return false
		}
	}
	return true
}
func part2(c []Connection, anchors map[int][2]int, target int) ([2]int, bool) {
	grid, err := GridFromConnection(c)
	if err != nil {

		var zero [2]int
		return zero, false
	}

	// while looping through the four orientation
	for range 2 {
		for range 4 {
			// 1. determine translation from origin and validate if viable
			// 1.a if not, then next iteration
			// 2. find index of target
			// 2.a if you miss, then continue
			// return the index + translation

			translation, ok := pickTranslation(anchors, grid)
			if !ok {
				grid.Clockwise()
				continue
			}
			if !isValidTranslation(anchors, grid, translation) {
				grid.Clockwise()
				continue
			}
			untranslated, ok := grid.FindCoord(target)
			if !ok {
				var zero [2]int
				return zero, false
			}
			return [2]int{
				untranslated[0] + translation[0],
				untranslated[1] + translation[1],
			}, true
		}
		grid.Reflect()
	}

	// exit with failure
	var zero [2]int
	return zero, false
}
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "need file path\n")
		os.Exit(1)
	}
	source := os.Args[1]
	if exists, err := aoc.FileExists(source); err != nil || !exists {
		fmt.Fprintf(os.Stderr, "%s is not a file\n", source)
		os.Exit(1)
	}
	input, err := readInput(source)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse input from %v with error:\n\t%v", source, err)
		os.Exit(1)
	}

	part1Res := part1(input)
	fmt.Printf("%+v\n", part1Res)

	part2Res, ok := part2(input, part2Anchors, 2026)
	if !ok {
		fmt.Fprintf(os.Stderr, "failed to compute part2")
		os.Exit(2)
	}
	fmt.Printf("\n%v", part2Res)

}
