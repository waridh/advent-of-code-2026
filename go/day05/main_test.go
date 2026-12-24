package main

import (
	"fmt"
	"testing"
)

type partTestCase struct {
	name     string
	input    []string
	expected int
}

func partTest(t *testing.T, tc partTestCase, fut func([]string) (int, error)) {
	t.Run(tc.name, func(t *testing.T) {
		got, err := fut(tc.input)
		msg := fmt.Sprintf("fut(%v) = %v, %v; want %v, nil", tc.input, got, err, tc.expected)

		if err != nil {
			t.Errorf("%v", msg)
		}
		if got != tc.expected {
			t.Errorf("%v", msg)
		}

	})
}

func TestPart1(t *testing.T) {
	partTest(t, partTestCase{
		expected: 4268,
		name:     "part1",
		input: []string{
			"[9]",
			"[*9]",
			"[/2]",
			"[1->9]",
			"[oct]",
			"[bksp]",
		},
	}, part1)
}
func TestPart2(t *testing.T) {
	partTest(t, partTestCase{
		expected: 35332647,
		name:     "part2",
		input: []string{
			"[9]",
			"[*9]",
			"[/2]",
			"[1->9]",
			"[oct]",
			"[bksp]",
		},
	}, part2)
}
