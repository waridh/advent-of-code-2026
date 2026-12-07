// NOTES:
// there are 6 variants
// We are writing a sort of small interpreter.
// there is a program and a track.
// The track is a repeating series of variants
// The program does not look at the current square that it is on
package main

import (
	"advent-of-code-2026/internal/aoc"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Color int

// faux enum type
const (
	Red Color = iota
	Orange
	Yellow
	Green
	Blue
	Violet
)

type TrackPattern []Color
type TrackProgram []Color

var part1TrackPattern TrackPattern = []Color{
	Red,
	Orange,
	Yellow,
	Green,
	Blue,
	Violet,
}

// returns (index, found) where found denotes if `c` was found in
// `colors`, and `index` is the index where a matching `Color` to
// `c` was found in `colors`.
func memColor(colors []Color, c Color) (int, bool) {
	acc := -1
	for i, v := range colors {
		if v == c {
			acc = i
			break
		}
	}

	var found bool
	if acc >= 0 && acc < len(colors) {
		found = true
	} else {
		found = false
	}
	return acc, found
}

// function that rotates the slice where the pivot
func day2RotateSlice(s []Color, pivot int) []Color {
	if len(s) == 0 {
		return s
	}
	p := pivot % len(s)
	return slices.Concat(s[p+1:], s[:p+1])
}

// Returns:
//
//	(distance, pattern_index) where
//
// Preconditions:
//   - `c` is inside pattern
func (pattern TrackPattern) computeDistance(start int, c Color) (int, int) {
	rearranged := day2RotateSlice(pattern, start)
	distance, found := memColor(rearranged, c)
	if !found {
		return -1, -1
	}
	return distance + 1, (distance + 1 + start) % len(pattern)
}

func loadInput(path string) ([]Color, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	program := strings.TrimSpace(string(data))
	return parseProgram(program)
}

// this function is for part 1 of advent of code day 2.
// It will return the distance that the input program would lead to
func part1(program TrackProgram) int {
	// 1. need to pin down the starting location
	// 2. the result is an accumulation; the max distance
	// is between cycles for part 1

	acc := 0
	patternPos := 0
	for _, v := range program {
		dist, newPos := part1TrackPattern.computeDistance(patternPos, v)
		acc += dist
		patternPos = newPos
	}
	return acc
}

func part2(program TrackProgram) int {
	// this is a different algorithm. The idea here is that
	// our input program could be rearranged. So this means
	// that out input should be rearranged into a counting
	// map of the times that you see some values.

	counter := make(map[Color]int)
	for _, v := range program {
		counter[v]++
	}

	// I would like to make an abstraction for the pattern so
	// that we could query the current progress through the
	// pattern and where it would be if it moves a certain
	// distance.

	acc := 0
	patternPos := 0
	for _, v := range program {
		dist, newPos := part1TrackPattern.computeDistance(patternPos, v)
		acc += dist
		patternPos = newPos
	}
	return acc
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "expected part1 or part2 subcommand with path to input file\n")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "part1":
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
	fmt.Printf("%v", part1(inputs))

}
