package main

import (
	"fmt"
	"testing"
)

func TestParser(t *testing.T) {
	tests := []struct {
		name         string
		inputProgram string
		expected     []Color
	}{
		{
			name:         "first",
			inputProgram: "roygbv",
			expected:     []Color{Red, Orange, Yellow, Green, Blue, Violet},
		},
		{
			name:         "second",
			inputProgram: "vbgyor",
			expected:     []Color{Violet, Blue, Green, Yellow, Orange, Red},
		},
		{
			name:         "third",
			inputProgram: "vvvvvv",
			expected: []Color{
				Violet,
				Violet,
				Violet,
				Violet,
				Violet,
				Violet,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseProgram(tc.inputProgram)
			if err != nil {
				t.Errorf("parseProgram(%v) = _, %v; %v, nil", tc.inputProgram, err, tc.expected)
			}
			if got != nil && tc.expected != nil {
				errMsg := fmt.Sprintf("part1(%v) = %v; want %v\n", tc.inputProgram, got, tc.expected)
				if len(got) != len(tc.expected) {
					t.Error(errMsg)
				}
				for i := range len(got) {
					if got[i] != tc.expected[i] {
						t.Error(errMsg)
					}
				}
			}
		})
	}
}
func TestMemColors(t *testing.T) {
	tests := []struct {
		name     string
		program  string
		c        Color
		expected int
	}{
		{
			name:     "first",
			program:  "roygbv",
			c:        Red,
			expected: 0,
		},
		{
			name:     "first",
			program:  "roygbv",
			c:        Green,
			expected: 3,
		},
		{
			name:     "first",
			program:  "roygbv",
			c:        Violet,
			expected: 5,
		},
		{
			name:     "second",
			program:  "vbgyor",
			c:        Orange,
			expected: 4,
		},
		{
			name:     "third",
			program:  "vvvvvv",
			c:        Violet,
			expected: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			program, _ := parseProgram(tc.program)
			got, found := memColor(program, tc.c)
			if !found {
				t.Errorf("memColor(%v) = _, %v; want %v, true", program, found, tc.expected)
			}
			errMsg := fmt.Sprintf("memColor(%v) = %v; want %v\n", program, got, tc.expected)
			if got != tc.expected {
				t.Error(errMsg)
			}
		})
	}
}
func TestPivotSlice(t *testing.T) {
	tests := []struct {
		name     string
		program  string
		pivot    int
		expected string
	}{
		{
			name:     "first",
			program:  "roygbv",
			pivot:    0,
			expected: "oygbvr",
		},
		{
			name:     "first",
			program:  "roygbv",
			pivot:    3,
			expected: "bvroyg",
		},
		{
			name:     "first",
			program:  "roygbv",
			pivot:    5,
			expected: "roygbv",
		},
		{
			name:     "second",
			program:  "vbgyor",
			pivot:    4,
			expected: "rvbgyo",
		},
		{
			name:     "third",
			program:  "vvvvvv",
			pivot:    1,
			expected: "vvvvvv",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			program, _ := parseProgram(tc.program)
			expected, _ := parseProgram(tc.expected)
			got := day2RotateSlice(program, tc.pivot)
			errMsg := fmt.Sprintf("day2RotateSlice(%v, %v) = %v; want %v\n", program, tc.pivot, got, expected)
			if len(got) != len(expected) {
				t.Error(errMsg)
			}
			for i := range len(got) {
				if got[i] != expected[i] {
					t.Error(errMsg)
				}
			}
		})
	}
}
func TestComputeDistance(t *testing.T) {
	tests := []struct {
		name     string
		pattern  string
		c        Color
		start    int
		distance int
		index    int
	}{
		{
			name:     "first",
			pattern:  "roygbv",
			start:    0,
			c:        Red,
			distance: 6,
			index:    0,
		},
		{
			name:     "first",
			pattern:  "roygbv",
			start:    5,
			c:        Red,
			distance: 1,
			index:    0,
		},
		{
			name:     "first",
			pattern:  "roygbv",
			start:    5,
			c:        Violet,
			distance: 6,
			index:    5,
		},
		{
			name:     "first",
			pattern:  "roygbv",
			start:    2,
			c:        Blue,
			distance: 2,
			index:    4,
		},
		{
			name:     "first",
			pattern:  "roygbv",
			start:    2,
			c:        Orange,
			distance: 5,
			index:    1,
		},
		{
			name:     "first",
			pattern:  "roygbv",
			start:    2,
			c:        Yellow,
			distance: 6,
			index:    2,
		},
		{
			name:     "first",
			pattern:  "roygbv",
			c:        Green,
			distance: 3,
			index:    3,
		},
		{
			name:     "first",
			pattern:  "roygbv",
			c:        Violet,
			distance: 5,
			index:    5,
		},
		{
			name:     "second",
			pattern:  "vbgyor",
			c:        Orange,
			distance: 4,
			index:    4,
		},
		{
			name:     "third",
			pattern:  "vvvvvv",
			c:        Violet,
			distance: 1,
			index:    1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var pattern TrackPattern
			pattern, _ = parseProgram(tc.pattern)
			distance, index := pattern.computeDistance(tc.start, tc.c)
			errMsg := fmt.Sprintf("%v.computeDistance(%v, %v) = %v, %v; want %v, %v\n", tc.pattern, tc.start, tc.c, distance, index, tc.distance, tc.index)
			if distance != tc.distance || index != tc.index {
				t.Error(errMsg)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name         string
		inputProgram string
		expected     int
	}{
		{
			name:         "first",
			inputProgram: "roygbv",
			expected:     11,
		},
		{
			name:         "second",
			inputProgram: "vbgyor",
			expected:     30,
		},
		{
			name:         "third",
			inputProgram: "vvvvvv",
			expected:     35,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			partial, err := parseProgram(tc.inputProgram)
			if err != nil {
				t.Errorf("unable to parse program: %v", tc.inputProgram)
			}
			got := part1(partial)
			if got != tc.expected {
				t.Errorf("part1(%v) = %d; want %d", tc.inputProgram, got, tc.expected)
			}
		})
	}
}
