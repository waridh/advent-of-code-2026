// NOTES:
// there are 6 variants
// We are writing a sort of small interpreter.
// there is a program and a track.
// The track is a repeating series of variants
// The program does not look at the current square that it is on
package main

import (
	"fmt"
	"slices"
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
	fmt.Printf("%v", rearranged)
	distance, found := memColor(rearranged, c)
	if !found {
		return -1, -1
	}
	return distance + 1, (distance + 1 + start) % len(pattern)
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

func main() {

}
