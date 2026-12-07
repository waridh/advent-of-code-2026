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

type Color uint8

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
	cursor := TrackCursor{
		pattern: slices.Clone(part1TrackPattern),
		index:   0,
	}
	for _, v := range program {
		cursor.MoveNext(v)
	}
	return cursor.Distance()
}

func optimizeProgram(tp TrackProgram) TrackProgram {
	counter := make(map[Color]int)
	for _, v := range tp {
		counter[v]++
	}
	rank := NewTrackCursor(part1TrackPattern).Front()
	slices.Reverse(rank)
	newProgram := TrackProgram{}
	for _, v := range rank {
		count := counter[v]
		for range count {
			newProgram = append(newProgram, v)
		}
	}
	return newProgram
}

func part2(program TrackProgram) int {
	// this is a different algorithm. The idea here is that
	// our input program could be rearranged. So this means
	// that out input should be rearranged into a counting
	// map of the times that you see some values.
	return part1(optimizeProgram(program))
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
		ret = part1(inputs)
	case Part2:
		ret = part2(inputs)
	default:
		fmt.Fprintf(os.Stderr, "unable to load inputs, Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("%v", ret)

}
