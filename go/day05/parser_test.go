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
	testParsePrimitive(t, []parseTestCase[Button]{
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
	testParsePrimitive(t, []parseTestCase[Button]{
		{expected: Append{}, name: "empty string", input: "", parsable: false},
		{expected: Append{value: 8}, name: "append", input: "8", parsable: true},
		{expected: Append{}, name: "div", input: "/79", parsable: false},
		{expected: Append{}, name: "arrow", input: "6->7", parsable: false},
		{expected: Append{}, name: "oct", input: "oct", parsable: false},
		{expected: Append{}, name: "bksp", input: "bksp", parsable: false},
		{expected: Append{}, name: "*674", input: "*674", parsable: false},
	}, parseAppend)
}
func TestParseDiv(t *testing.T) {
	testParsePrimitive(t, []parseTestCase[Button]{
		{expected: Div{}, name: "empty string", input: "", parsable: false},
		{expected: Div{}, name: "append", input: "8", parsable: false},
		{expected: Div{value: 79}, name: "div", input: "/79", parsable: true},
		{expected: Div{}, name: "arrow", input: "6->7", parsable: false},
		{expected: Div{}, name: "oct", input: "oct", parsable: false},
		{expected: Div{}, name: "bksp", input: "bksp", parsable: false},
		{expected: Div{}, name: "*674", input: "*674", parsable: false},
	}, parseDiv)
}
func TestParseOct(t *testing.T) {
	testParsePrimitive(t, []parseTestCase[Button]{
		{expected: Oct{}, name: "empty string", input: "", parsable: false},
		{expected: Oct{}, name: "append", input: "8", parsable: false},
		{expected: Oct{}, name: "div", input: "/79", parsable: false},
		{expected: Oct{}, name: "arrow", input: "6->7", parsable: false},
		{expected: Oct{}, name: "oct", input: "oct", parsable: true},
		{expected: Oct{}, name: "bksp", input: "bksp", parsable: false},
		{expected: Oct{}, name: "*674", input: "*674", parsable: false},
	}, parseOct)
}
func TestParseBksp(t *testing.T) {
	testParsePrimitive(t, []parseTestCase[Button]{
		{expected: Bksp{}, name: "empty string", input: "", parsable: false},
		{expected: Bksp{}, name: "append", input: "8", parsable: false},
		{expected: Bksp{}, name: "div", input: "/79", parsable: false},
		{expected: Bksp{}, name: "arrow", input: "6->7", parsable: false},
		{expected: Bksp{}, name: "oct", input: "oct", parsable: false},
		{expected: Bksp{}, name: "bksp", input: "bksp", parsable: true},
		{expected: Bksp{}, name: "*674", input: "*674", parsable: false},
	}, parseBksp)
}
func TestParseConvert(t *testing.T) {
	testParsePrimitive(t, []parseTestCase[Button]{
		{expected: Convert{}, name: "empty string", input: "", parsable: false},
		{expected: Convert{}, name: "append", input: "8", parsable: false},
		{expected: Convert{}, name: "div", input: "/79", parsable: false},
		{expected: Convert{from: 6, to: 7}, name: "convert", input: "6->7", parsable: true},
		{expected: Convert{}, name: "oct", input: "oct", parsable: false},
		{expected: Convert{}, name: "bksp", input: "bksp", parsable: false},
		{expected: Convert{}, name: "*674", input: "*674", parsable: false},
	}, parseConvert)
}
func TestParseUnwrapButton(t *testing.T) {
	testParsePrimitive(t, []parseTestCase[string]{
		{expected: "", name: "empty pass", input: "[]", parsable: true},
		{expected: "", name: "empty string", input: "", parsable: false},
		{expected: "[", name: "empty string", input: "[", parsable: false},
		{expected: "]", name: "empty string", input: "]", parsable: false},
		{expected: "7", name: "empty string", input: "[7]", parsable: true},
	}, unwrapButton)
}
func TestParseButton(t *testing.T) {
	testParsePrimitive(t, []parseTestCase[Button]{
		{expected: Append{value: 8}, name: "empty pass", input: "[8]", parsable: true},
		{expected: Div{value: 79}, name: "div", input: "[/79]", parsable: true},
		{expected: Convert{from: 6, to: 7}, name: "convert", input: "[6->7]", parsable: true},
		{expected: Oct{}, name: "oct", input: "[oct]", parsable: true},
		{expected: Bksp{}, name: "bksp", input: "[bksp]", parsable: true},
		{expected: Mult{value: 674}, name: "*674", input: "[*674]", parsable: true},
		{expected: nil, name: "empty pass", input: "[]", parsable: false},
		{expected: nil, name: "empty string", input: "", parsable: false},
		{expected: nil, name: "empty string", input: "[", parsable: false},
		{expected: nil, name: "empty string", input: "]", parsable: false},
	}, ParseButton)
}
