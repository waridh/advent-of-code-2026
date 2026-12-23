package main

import (
	"fmt"
	"testing"
)

func TestPart1(t *testing.T) {
	tests := [...]struct {
		name     string
		input    []string
		expected int
	}{
		{expected: 4268, name: "1", input: []string{
			"[9]",
			"[*9]",
			"[/2]",
			"[1->9]",
			"[oct]",
			"[bksp]",
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := part1(tc.input)
			msg := fmt.Sprintf("part1(%v) = %v, %v; want %v, nil", tc.input, got, err, tc.expected)

			if err != nil {
				t.Errorf("%v", msg)
			}
			if got != tc.expected {
				t.Errorf("%v", msg)
			}

		})
	}
}
