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
func TestOptimizer(t *testing.T) {
	tests := []struct {
		name         string
		inputProgram string
		expected     []Color
	}{
		{
			name:         "first",
			inputProgram: "vrvbvg",
			expected: []Color{
				Red,
				Violet,
				Violet,
				Violet,
				Blue,
				Green,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			partial, err := parseProgram(tc.inputProgram)
			if err != nil {
				t.Errorf("unable to parse program: %v", tc.inputProgram)
			}
			got := optimizeProgram(partial)
			for i := range got {
				if got[i] != tc.expected[i] {
					t.Errorf("optimizeProgram(%v) = %d; want %d", tc.inputProgram, got, tc.expected)
				}

			}
		})
	}
}
func TestPart2(t *testing.T) {
	tests := []struct {
		name         string
		inputProgram string
		expected     int
	}{
		{
			name:         "first",
			inputProgram: "vrvbvg",
			expected:     33,
		},
		{
			name:         "second",
			inputProgram: "groovyyoyo",
			expected:     55,
		},
		{
			name:         "third",
			inputProgram: "roygbvroygbvroygbv",
			expected:     103,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			partial, err := parseProgram(tc.inputProgram)
			if err != nil {
				t.Errorf("unable to parse program: %v", tc.inputProgram)
			}
			got := part2(partial)
			if got != tc.expected {
				t.Errorf("part2(%v) = %d; want %d", tc.inputProgram, got, tc.expected)
			}
		})
	}
}
