package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestConstraintsEval(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		target   ID
		expected [2]int
	}{
		{
			name: "at test",
			input: []string{
				"A is at 10606,13707",
			},
			target:   "A",
			expected: [2]int{10606, 13707},
		},
		{
			name: "full at test",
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
			target:   "A",
			expected: [2]int{10606, 13707},
		},
		{
			name: "from test",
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
			target:   "B",
			expected: [2]int{10623, 13546},
		},
		{
			name: "C",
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
			target:   "C",
			expected: [2]int{10410, 13777},
		},
		{
			name: "D",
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
			target:   "D",
			expected: [2]int{10501, 13717},
		},
		{
			name: "full test",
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
			target:   "SHOVEL",
			expected: [2]int{10185, 13797},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cons, err := ParseLines(Seq2FromSeq(slices.Values(tc.input)))
			if err != nil {
				t.Errorf("failed to load into constraints:\n%v", tc.input)
			}
			got, err := cons.Eval(tc.target)
			msg := fmt.Sprintf("cons.Eval(%v) = %v, %v; want %v, nil", tc.input, got, err, tc.expected)
			if err != nil || got != tc.expected {
				t.Error(msg)
			}
		})
	}
}
