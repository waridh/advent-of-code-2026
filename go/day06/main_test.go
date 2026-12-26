package main

import (
	"fmt"
	"testing"
)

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
func TestPart2(t *testing.T) {
	test := struct {
		input    []Connection
		anchors  map[int][2]int
		target   int
		expected [2]int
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
		anchors: map[int][2]int{
			1: {11, 20},
			2: {10, 22},
			3: {12, 20},
		},
		target:   7,
		expected: [2]int{12, 22},
	}
	got, ok := part2(test.input, test.anchors, test.target)
	msg := fmt.Sprintf("part2(%v, %v, %v)=%v, %v; want %v, true", test.input, test.anchors, test.target, got, ok, test.expected)
	if !ok || got != test.expected {
		t.Error(msg)
	}
}
