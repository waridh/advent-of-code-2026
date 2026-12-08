// main function for the day 3
package main

import (
	"advent-of-code-2026/internal/aoc"
	"fmt"
	"os"
	"strings"
)

func part1(arena string) (int, error) {
	forest, err := NewForest(arena)
	if err != nil {
		return -1, err
	}
	maxSquareSize := min(forest.Cols(), forest.Rows())
	if maxSquareSize < 2 {
		return 0, nil
	}

	acc := 0
	for size := uint(2); size <= maxSquareSize; size++ {
		ss, err := NewSquareScope(forest, uint(size), 0)
		if err != nil {
			return -1, err
		}
		for i := range ss.Rows() {
			for j := range ss.Cols() {
				if ss.IsArtificial(i, j) {
					acc++
				}
			}
		}
	}
	return acc, nil
}

// function that computes the different possible tilt combination
func tiltCombination(size uint) uint {
	return size - 1
}
func part2(arena string) (int, error) {
	forest, err := NewForest(arena)
	if err != nil {
		return -1, err
	}
	maxSquareSize := min(forest.Cols(), forest.Rows())
	if maxSquareSize < 2 {
		return 0, nil
	}

	acc := 0
	for size := uint(2); size <= maxSquareSize; size++ {
		for tilt := range tiltCombination(size) {
			ss, err := NewSquareScope(forest, uint(size), tilt)
			if err != nil {
				return -1, err
			}
			for i := range ss.Rows() {
				for j := range ss.Cols() {
					if ss.IsArtificial(i, j) {
						acc++
					}
				}
			}
		}
	}
	return acc, nil
}
func loadInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

type Part int

const (
	Part1 Part = iota
	Part2
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "expected part1 or part2 subcommand with path to input file\n")
		os.Exit(1)
	}
	var part Part
	switch os.Args[1] {
	case "part1":
		part = Part1
	case "part2":
		part = Part2
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n", os.Args[1])
		os.Exit(1)
	}

	// input validation
	source := os.Args[2]
	if exists, err := aoc.FileExists(source); err != nil || !exists {
		fmt.Fprintf(os.Stderr, "Error: %s is not a file", source)
		os.Exit(1)
	}

	// real input loading
	inputs, err := loadInput(source)
	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to load inputs, Error: %v\n", err)
		os.Exit(1)
	}
	var ret int
	switch part {
	case Part1:
		ret, err = part1(inputs)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case Part2:
		ret, err = part2(inputs)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unable to load inputs, Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("%v", ret)

}
