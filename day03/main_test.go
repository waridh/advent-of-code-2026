package main

import (
	"fmt"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name: "1.1",
			input: `#...#
.....
.....
.....
#...#`,
			expected: 1,
		}, {
			name: "1.2",
			input: `.#..#
.....
.....
.#..#
.....
`,
			expected: 1,
		}, {
			name: "1.3",
			input: `.....
.....
.##..
.##..
.....
`,
			expected: 1,
		}, {
			name: "1.4",
			input: `#.###
.##.#
##.##
.#.#.
.##.#
`,
			expected: 1,
		},
		{
			name: "2.1",
			input: `#..#
.##.
.##.
#..#
`,
			expected: 2,
		},
		{
			name: "2.2",
			input: `#...#
.....
..#.#
.....
#.#.#
`,
			expected: 2,
		},
		{
			name: "2.3",
			input: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`,
			expected: 2,
		},
		{
			name: "2.4",
			input: `.##..
.##.#
.....
#.##.
..##.
`,
			expected: 2,
		}, {
			name: "5",
			input: `#.#.#
.....
#.#.#
.....
#.#.#
`,
			expected: 5,
		}, {
			name: "30",
			input: `#####
#####
#####
#####
#####
`,
			expected: 30,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := part1(tc.input)
			errMsg := fmt.Sprintf("part1(%v) = %v, %v; want %v, nil", tc.input, got, err, tc.expected)
			if err != nil {
				t.Error(errMsg)
			}
			if got != tc.expected {
				t.Error(errMsg)
			}
		})
	}
}
func TestPart2(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name: "1.1",
			input: `#...#
.....
.....
.....
#...#`,
			expected: 1,
		}, {
			name: "1.2",
			input: `.#...
....#
.....
#....
...#.
`,
			expected: 1,
		}, {
			name: "1.3",
			input: `..#..
.....
#...#
.....
..#..
`,
			expected: 1,
		}, {
			name: "1.4",
			input: `....#..
.......
#......
.......
......#
.......
..#....
`,
			expected: 1,
		},
		{
			name: "6.1",
			input: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
`,
			expected: 6,
		},
		{
			name: "6.2",
			input: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`,
			expected: 6,
		},
		{
			name: "5",
			input: `#.###
.##.#
##.##
.#.#.
.##.#
`,
			expected: 5,
		}, {
			name: "30",
			input: `#######
#######
#######
#######
#######
#######
#######
`,
			expected: 196,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := part2(tc.input)
			errMsg := fmt.Sprintf("part1(%v) = %v, %v; want %v, nil", tc.input, got, err, tc.expected)
			if err != nil {
				t.Error(errMsg)
			}
			if got != tc.expected {
				t.Error(errMsg)
			}
		})
	}
}
