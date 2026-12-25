package main

import "testing"

func TestPart1(t *testing.T) {
	test := struct {
		input    []Connection
		expected int
	}{
		input: []Connection{
			{root: 7, others: []int{8}},
			{root: 6, others: []int{9, 8}},
			{root: 1, others: []int{4, 6}},
			{root: 5, others: []int{7, 6, 2}},
			{root: 9, others: []int{2, 4}},
			{root: 3, others: []int{1}},
			{root: 8, others: []int{3}},
		},
		expected: 6,
	}
	got := part1(test.input)
	if got != test.expected {
		t.Errorf("part1(%v) = %v; want %v", test.input, got, test.expected)
	}
}
