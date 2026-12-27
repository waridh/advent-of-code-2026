package main

import (
	"fmt"
	"iter"
	"slices"
	"testing"
)

func TestParseLinePass(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected Expr
	}{
		{
			name:  "parsing at",
			input: "A is at 10606,13707",
			expected: At{
				id: "A",
				X:  10606,
				Y:  13707,
			},
		},
		{
			name:  "parsing from",
			input: "B is +17,-161 from A",
			expected: From{
				id:  "B",
				Ref: "A",
				X:   17,
				Y:   -161,
			},
		},
		{
			name:  "parsing from 2",
			input: "C is -91,+60 from D",
			expected: From{
				id:  "C",
				Ref: "D",
				X:   -91,
				Y:   60,
			},
		},
		{
			name:  "between 1",
			input: "D is between E and B",
			expected: Between{
				id: "D",
				Pair: [2]ID{
					"E",
					"B",
				},
			},
		},
		{
			name:  "between 2",
			input: "SHOVEL is between F and C",
			expected: Between{
				id: "SHOVEL",
				Pair: [2]ID{
					"F",
					"C",
				},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseLine(tc.input)
			msg := fmt.Sprintf("ParseLine(%v) = %v, %v; want %v, nil", tc.input, got, err, tc.expected)
			if err != nil || got != tc.expected {
				t.Error(msg)
			}
		})
	}
}

func Seq2FromSeq[T any](i iter.Seq[T]) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for v := range i {
			if !yield(v, nil) {
				return
			}
		}
	}
}
func TestParseLines(t *testing.T) {
	test := struct {
		name     string
		input    []string
		expected map[ID]Expr
	}{
		name: "full parse into map",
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
		expected: map[ID]Expr{
			"A": At{
				id: "A",
				X:  10606,
				Y:  13707,
			},
			"E": At{
				id: "E",
				X:  10379,
				Y:  13888,
			},
			"G": From{
				id:  "G",
				X:   0,
				Y:   0,
				Ref: "H",
			},
			"F": At{
				X: 9960,
				Y: 13817,
			},
			"B": From{
				id:  "B",
				Ref: "A",
				X:   17,
				Y:   -161,
			},

			"C": From{
				id:  "C",
				Ref: "D",
				X:   -91,
				Y:   60,
			},

			"D": Between{
				id: "D",
				Pair: [2]ID{
					"E",
					"B",
				},
			},

			"SHOVEL": Between{
				id: "SHOVEL",
				Pair: [2]ID{
					"F",
					"C",
				},
			},
		},
	}
	got, err := ParseLines(Seq2FromSeq(slices.Values(test.input)))
	msg := fmt.Sprintf("ParseLines(%v) = %v, %v; want %v, nil", test.input, got, err, test.expected)
	econs := NewConstraintsFromMapping(test.expected)
	if err != nil || got.Equal(econs) {
		t.Error(msg)
	}

}
