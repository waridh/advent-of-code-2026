package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name         string
		inputProgram TrackProgram
		expected     int
	}{
		{
			name:         "first",
			inputProgram: TrackProgram{Red, Orange, Yellow, Green, Blue, Violet},
			expected:     11,
		},
		{
			name:         "second",
			inputProgram: TrackProgram{Violet, Blue, Green, Yellow, Orange, Red},
			expected:     30,
		},
		{
			name: "third",
			inputProgram: TrackProgram{
				Violet,
				Violet,
				Violet,
				Violet,
				Violet,
				Violet,
			},
			expected: 35,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := part1(tc.inputProgram)
			if got != tc.expected {
				t.Errorf("part1(%v) = %d; want %d", tc.inputProgram, got, tc.expected)
			}
		})
	}
	t.Errorf("sample failure")

}
