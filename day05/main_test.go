package main

import (
	"reflect"
	"testing"
)

func TestLexerUnit(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected Token
	}{
		{
			name:     "lbracket",
			input:    "[",
			expected: Token{Literal: "[", Type: LBRACKET},
		},
		{
			name:     "rbracket",
			input:    "]",
			expected: Token{Literal: "]", Type: RBRACKET},
		},
		{
			name:     "slash",
			input:    "/",
			expected: Token{Literal: "/", Type: SLASH},
		},
		{
			name:     "arrow",
			input:    "->",
			expected: Token{Literal: "->", Type: ARROW},
		},
		{
			name:     "symbol",
			input:    "oct",
			expected: Token{Literal: "oct", Type: TOKSYMBOL},
		},
		{
			name:     "symbol2",
			input:    "bksp",
			expected: Token{Literal: "bksp", Type: TOKSYMBOL},
		},
		{
			name:     "int",
			input:    "7",
			expected: Token{Literal: "7", Type: TOKINT},
		},
		{
			name:     "int",
			input:    "7z",
			expected: Token{Literal: "7z", Type: TOKILLEGAL},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lex := NewLexer(tc.input)
			tok := lex.NextToken()
			if tok != tc.expected {
				t.Errorf("NextToken(%v) = %v; want %v", tc.input, tok, tc.expected)
			}
		})
	}
}
func TestLexer(t *testing.T) {
	type Expected struct {
		expectedType    TokenType
		expectedLiteral string
	}
	tests := []struct {
		name     string
		input    string
		expected []Expected
	}{
		{
			name:  "append",
			input: "[9]",
			expected: []Expected{
				{expectedType: LBRACKET, expectedLiteral: "["},
				{expectedType: TOKINT, expectedLiteral: "9"},
				{expectedType: RBRACKET, expectedLiteral: "]"},
				{expectedType: EOF, expectedLiteral: ""},
			},
		},
		{
			name:  "mult",
			input: "[*9]",
			expected: []Expected{
				{expectedType: LBRACKET, expectedLiteral: "["},
				{expectedType: STAR, expectedLiteral: "*"},
				{expectedType: TOKINT, expectedLiteral: "9"},
				{expectedType: RBRACKET, expectedLiteral: "]"},
				{expectedType: EOF, expectedLiteral: ""},
			},
		},
		{
			name:  "div",
			input: "[/2]",
			expected: []Expected{
				{expectedType: LBRACKET, expectedLiteral: "["},
				{expectedType: SLASH, expectedLiteral: "/"},
				{expectedType: TOKINT, expectedLiteral: "2"},
				{expectedType: RBRACKET, expectedLiteral: "]"},
				{expectedType: EOF, expectedLiteral: ""},
			},
		},
		{
			name:  "oct",
			input: "[oct]",
			expected: []Expected{
				{expectedType: LBRACKET, expectedLiteral: "["},
				{expectedType: TOKSYMBOL, expectedLiteral: "oct"},
				{expectedType: RBRACKET, expectedLiteral: "]"},
				{expectedType: EOF, expectedLiteral: ""},
			},
		},
		{
			name:  "bksp",
			input: "[bksp]",
			expected: []Expected{
				{expectedType: LBRACKET, expectedLiteral: "["},
				{expectedType: TOKSYMBOL, expectedLiteral: "bksp"},
				{expectedType: RBRACKET, expectedLiteral: "]"},
				{expectedType: EOF, expectedLiteral: ""},
			},
		},
		{
			name:  "arrow",
			input: "[1->9]",
			expected: []Expected{
				{expectedType: LBRACKET, expectedLiteral: "["},
				{expectedType: TOKINT, expectedLiteral: "1"},
				{expectedType: ARROW, expectedLiteral: "->"},
				{expectedType: TOKINT, expectedLiteral: "9"},
				{expectedType: RBRACKET, expectedLiteral: "]"},
				{expectedType: EOF, expectedLiteral: ""},
			},
		},
		{
			name:  "complex",
			input: "[9][*9][1->9]",
			expected: []Expected{
				{expectedType: LBRACKET, expectedLiteral: "["},
				{expectedType: TOKINT, expectedLiteral: "9"},
				{expectedType: RBRACKET, expectedLiteral: "]"},

				{expectedType: LBRACKET, expectedLiteral: "["},
				{expectedType: STAR, expectedLiteral: "*"},
				{expectedType: TOKINT, expectedLiteral: "9"},
				{expectedType: RBRACKET, expectedLiteral: "]"},

				{expectedType: LBRACKET, expectedLiteral: "["},
				{expectedType: TOKINT, expectedLiteral: "1"},
				{expectedType: ARROW, expectedLiteral: "->"},
				{expectedType: TOKINT, expectedLiteral: "9"},
				{expectedType: RBRACKET, expectedLiteral: "]"},
				{expectedType: EOF, expectedLiteral: ""},
			},
		}}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLexer(tc.input)
			for _, expected := range tc.expected {
				currTok := l.NextToken()
				if expected.expectedType != currTok.Type {
					t.Errorf("found %v; want %v; input %v", currTok.Type, expected.expectedType, tc.input)
				}
				if expected.expectedLiteral != currTok.Literal {
					t.Errorf("found %v; want %v; input %v", currTok.Literal, expected.expectedLiteral, tc.input)
				}
			}
		})
	}
}

func TestNextCommand(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected Command
	}{
		{
			name:  "append",
			input: "[9]",
			expected: Command{
				Token: Token{Literal: "[", Type: LBRACKET},
				Expression: IntLiteral{
					Token: Token{Literal: "9", Type: TOKINT},
					Value: 9,
				},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
		})
	}
}
func TestParser(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Command
	}{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
		})
	}
}

func TestPart1(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
		})
	}
}
