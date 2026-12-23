package main

import (
	"fmt"
	"testing"
)

type parseTestCase[T comparable] struct {
	name     string
	input    string
	parsable bool
	expected T
}

// helper function that runs the shared assertion logic
func testParsePrimitive[T comparable](t *testing.T, tests []parseTestCase[T], testFn func(string) (T, bool)) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := testFn(tc.input)
			msg := fmt.Sprintf("FUT(%v) = %v, %v; want %v, %v", tc.input, got, ok, tc.expected, tc.parsable)
			if ok != tc.parsable || got != tc.expected {
				t.Errorf("%v", msg)
			}
		})
	}

}

func TestParseMult(t *testing.T) {
	testParsePrimitive(t, []parseTestCase[Mult]{
		{expected: Mult{}, name: "empty string", input: "", parsable: false},
		{expected: Mult{}, name: "append", input: "8", parsable: false},
		{expected: Mult{}, name: "div", input: "/79", parsable: false},
		{expected: Mult{}, name: "arrow", input: "6->7", parsable: false},
		{expected: Mult{}, name: "oct", input: "oct", parsable: false},
		{expected: Mult{}, name: "bksp", input: "bksp", parsable: false},
		{expected: Mult{value: 674}, name: "*674", input: "*674", parsable: true},
	}, parseMult)
}
func TestParseAppend(t *testing.T) {
	testParsePrimitive(t, []parseTestCase[Append]{
		{expected: Append{}, name: "empty string", input: "", parsable: false},
		{expected: Append{value: 8}, name: "append", input: "8", parsable: true},
		{expected: Append{}, name: "div", input: "/79", parsable: false},
		{expected: Append{}, name: "arrow", input: "6->7", parsable: false},
		{expected: Append{}, name: "oct", input: "oct", parsable: false},
		{expected: Append{}, name: "bksp", input: "bksp", parsable: false},
		{expected: Append{}, name: "*674", input: "*674", parsable: false},
	}, parseAppend)
}
