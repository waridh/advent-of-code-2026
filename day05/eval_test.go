package main

import "testing"

func getCommands(input string) ([]Command, error) {
	l := NewLexer(input)
	p := NewParser(&l)
	return p.ParseCommands()
}
func TestEval(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		initial  int
		expected int
	}{
		{
			name:     "empty",
			input:    "",
			initial:  0,
			expected: 0,
		},
		{
			name:     "different initial",
			input:    "",
			initial:  9,
			expected: 9,
		},
		{
			name:     "basic append",
			input:    "[9]",
			initial:  0,
			expected: 9,
		},
		{
			name:     "append append",
			input:    "[9][9]",
			initial:  0,
			expected: 99,
		},
		{
			name:     "append append bksp",
			input:    "[4][9][bksp]",
			initial:  0,
			expected: 4,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmds, err := getCommands(tc.input)
			if err != nil {
				t.Fatalf("%v", err)
			}
			got, err := Eval(cmds, tc.initial)
			if err != nil {
				t.Errorf("Eval returned err: %v", err)
			}
			if got != tc.expected {
				t.Errorf("Eval(%v) = %v; want %v", tc.input, got, tc.expected)
			}
		})
	}
}
