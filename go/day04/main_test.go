package main

import (
	"fmt"
	"testing"
)

func TestPart1Predicate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		size     int
		expected bool
	}{
		{
			name:     "1.1",
			input:    "rgbrgbrgbr",
			size:     1,
			expected: false,
		}, {
			name:     "1.1.1",
			input:    "rgbrgbrgbr",
			size:     2,
			expected: false,
		}, {
			name:     "1.1.2",
			input:    "rgbrgbrgbr",
			size:     3,
			expected: true,
		}, {
			name:     "1.1.3",
			input:    "rgbrgbrgbr",
			size:     6,
			expected: true,
		}, {
			name:     "1.2",
			input:    "?rv",
			size:     1,
			expected: false,
		}, {
			name:     "1.2.2",
			input:    "?rv",
			size:     2,
			expected: true,
		}, {
			name:     "1.3",
			input:    "o??v???y",
			size:     5,
			expected: true,
		}, {
			name:     "1.3",
			input:    "o??v???y",
			size:     3,
			expected: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := checkLength(Line(tc.input), tc.size)
			errMsg := fmt.Sprintf("checkLength(%v, %v) = %v; want %v", tc.input, tc.size, got, tc.expected)
			if got != tc.expected {
				t.Error(errMsg)
			}
		})
	}
}
func TestPart1(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "1.1",
			input:    "rgbrgbrgbr",
			expected: 3,
		}, {
			name:     "1.2",
			input:    "?rv",
			expected: 2,
		}, {
			name:     "1.3",
			input:    "o??v???y",
			expected: 5,
		}, {
			name:     "1.4",
			input:    "??bg?v??",
			expected: 4,
		},
		{
			name:     "1.5",
			input:    "??b?????",
			expected: 1,
		},
		{
			name:     "1.6",
			input:    "???",
			expected: 1,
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
