package main

import (
	"fmt"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected uint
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
			got, err := Part1(tc.input)
			errMsg := fmt.Sprintf("Part1(%v) = %v, %v; want %v, nil", tc.input, got, err, tc.expected)
			if err != nil {
				t.Error(errMsg)
			}
			if got != tc.expected {
				t.Error(errMsg)
			}
		})
	}
}
