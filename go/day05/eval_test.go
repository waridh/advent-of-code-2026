/* This file contains the tests for the evaluation of buttons
 */

package main

import (
	"fmt"
	"testing"
)

func TestEvalStep(t *testing.T) {
	tests := [...]struct {
		name     string
		initial  int
		input    Button
		expected int
	}{
		{expected: 7, name: "[7]", initial: 0, input: Append{value: 7}},
		{expected: 0, name: "[*7]", initial: 0, input: Mult{value: 7}},
		{expected: 88, name: "[44][*2]", initial: 44, input: Mult{value: 2}},
		{expected: 2, name: "[5][/2]", initial: 5, input: Div{value: 2}},
		{expected: 3, name: "[6][/2]", initial: 6, input: Div{value: 2}},
		{expected: 808, name: "[101][1->8]", initial: 101, input: Convert{from: 1, to: 8}},
		{expected: 173, name: "[123][oct]", initial: 123, input: Oct{}},
		{expected: 2, name: "[26][bksp]", initial: 26, input: Bksp{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := EvalStep(tc.input, tc.initial)
			msg := fmt.Sprintf("EvalStep(%v) = %v; want %v", tc.input, got, tc.expected)

			if got != tc.expected {
				t.Errorf("%v", msg)
			}

		})
	}
}
func TestEval(t *testing.T) {
	tests := [...]struct {
		name     string
		initial  int
		input    []Button
		expected int
	}{
		{expected: 7, name: "[7]", initial: 0, input: []Button{Append{value: 7}}},
		{expected: 0, name: "[*7]", initial: 0, input: []Button{Mult{value: 7}}},
		{expected: 88, name: "[44][*2]", initial: 0, input: []Button{Append{value: 44}, Mult{value: 2}}},
		{expected: 2, name: "[5][/2]", initial: 0, input: []Button{Append{value: 5}, Div{value: 2}}},
		{expected: 3, name: "[6][/2]", initial: 0, input: []Button{Append{value: 6}, Div{value: 2}}},
		{expected: 808, name: "[101][1->8]", initial: 0, input: []Button{Append{value: 101}, Convert{from: 1, to: 8}}},
		{expected: 173, name: "[123][oct]", initial: 0, input: []Button{Append{value: 123}, Oct{}}},
		{expected: 2, name: "[26][bksp]", initial: 0, input: []Button{Append{value: 26}, Bksp{}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Eval(tc.input, tc.initial)
			msg := fmt.Sprintf("EvalStep(%v) = %v; want %v", tc.input, got, tc.expected)

			if got != tc.expected {
				t.Errorf("%v", msg)
			}

		})
	}
}
