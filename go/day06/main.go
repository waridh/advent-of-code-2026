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

func part1([]Connection) int {
	/* For this one, we just need to find out what is the value in the middle of
	the grid from the input*/
	return 0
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
	fmt.Printf("%v\n", input)
	grid, err := GridFromConnection(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse connections into grid: %v", err)
	}
	fmt.Printf("\n%+v", grid)
}
