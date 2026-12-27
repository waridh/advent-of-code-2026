package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestPart1(t *testing.T) {
	test := struct {
		input    []string
		expected [2]int
	}{
		input: []string{
			"A is at 10606,13707",
			"B is +17,-161 from A",
			"C is -91,+60 from D",
			"E is at 10379,13888",
			"G is +0,-0 from H",
			"SHOVEL is between F and C",
			"F is at 9960,13817",
			"D is between E and B",
		},
		expected: [2]int{10185, 13797},
	}
	res, err := part1(Seq2FromSeq(slices.Values(test.input)))
	msg := fmt.Sprintf("part1(%v) = %v, %v; want %v", test.input, res, err, test.expected)
	if err != nil || res != test.expected {
		t.Error(msg)
	}

}
