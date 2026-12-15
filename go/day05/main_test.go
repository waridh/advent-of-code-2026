package main

import (
	"slices"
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

type prefixTest struct {
	operator string
	operand  any
}

type infixTest struct {
	operator string
	left     any
	right    any
}

func testIntLiteral(t *testing.T, expr Expression, expected int) bool {
	val, ok := expr.(*IntLiteral)
	if !ok {
		t.Errorf("got %v; want IntLiteral{%v}", expr, expected)
		return false
	}
	if val.Value != expected {
		t.Errorf("got IntLiteral{%v}; want IntLiteral{%v}", val.Value, expected)

		return false
	}
	return true
}
func testIdentifier(t *testing.T, expr Expression, expected string) bool {
	val, ok := expr.(*Identifier)
	if !ok {
		t.Errorf("got %v; want Identifier{%v}", expr, expected)
		return false
	}
	if val.Identifier != expected {
		t.Errorf("got Identifier{%v}; want Identifier{%v}", val.Identifier, expected)
		return false
	}
	return true
}
func testPrefix(t *testing.T, expr Expression, expected prefixTest) bool {
	val, ok := expr.(*Prefix)
	if !ok {
		t.Errorf("got %v; want Prefix{%v}", expr, expected)
		return false
	}
	if val.Operator != expected.operator {
		t.Errorf("Prefix got Operator=%v; want operator=%v", val.Operator, expected.operator)
		return false
	}
	if !testExpression(t, val.Operand, expected.operand) {
		t.Errorf("Prefix got Operand=%v; want operator=%v", val.Operand, expected.operand)
		return false
	}
	return true
}
func testInfix(t *testing.T, expr Expression, expected infixTest) bool {
	val, ok := expr.(*Infix)
	if !ok {
		t.Errorf("got %v; want Infix{%v}", expr, expected)
		return false
	}
	if val.Operator != expected.operator {
		t.Errorf("Infix got Operator=%v; want operator=%v", val.Operator, expected.operator)
		return false
	}
	if !testExpression(t, val.Left, expected.left) {
		t.Errorf("Infix got Left=%v; want left=%v", val.Left, expected.left)
		return false
	}
	if !testExpression(t, val.Right, expected.right) {
		t.Errorf("Infix got Right=%v; want right=%v", val.Right, expected.right)
		return false
	}
	return true
}

func testExpression(t *testing.T, expr Expression, expected any) bool {
	switch v := expected.(type) {
	case string:
		return testIdentifier(t, expr, v)
	case int:
		return testIntLiteral(t, expr, v)
	case prefixTest:
		return testPrefix(t, expr, v)
	case infixTest:
		return testInfix(t, expr, v)
	default:
		t.Fatalf("Expected value not a supported type %v", expected)
		return false
	}
}

// Helper that tests commands where expected is the expression that is
// held inside the command. Acts as an unwrapper for the command type.
func testCommand(t *testing.T, cmd *Command, expected any) bool {
	if cmd == nil {
		t.Errorf("cmd was nil")
		return false
	}
	if cmd.Token.Literal != "[" {
		t.Errorf("expecting Command token literal to be [, found %v", cmd.Token.Literal)
		return false
	}
	return testExpression(t, cmd.Expression, expected)
}

func testCommands(t *testing.T, cmds []Command, expected []any) bool {
	if len(cmds) != len(expected) {
		t.Errorf("length mismatch between %v and %v", cmds, expected)
	}
	for i, exp := range expected {
		match := testCommand(t, &cmds[i], exp)
		if !match {
			t.Errorf("cmd mismatch at %v; got %v; want %v", i, cmds[i], exp)
			return false
		}
	}
	return true
}
func TestExpression(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected any
	}{
		{
			name:     "append",
			input:    "9",
			expected: 9,
		},
		{
			name:  "star",
			input: "*9",
			expected: prefixTest{
				operator: "*",
				operand:  9,
			},
		},
		{
			name:  "slash",
			input: "/10",
			expected: prefixTest{
				operator: "/",
				operand:  10,
			},
		},
		{
			name:  "arrow",
			input: "7->94",
			expected: infixTest{
				operator: "->",
				left:     7,
				right:    94,
			},
		},
		{
			name:     "oct",
			input:    "oct",
			expected: "oct",
		},
		{
			name:     "bksp",
			input:    "bksp",
			expected: "bksp",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLexer(tc.input)
			p := NewParser(&l)
			got, err := p.parseExpression()
			if err != nil {
				t.Errorf("error: %v; got %v; want %v", err, got, tc.expected)
			}
			if got == nil {
				t.Errorf("got %v; want %v", got, tc.expected)
			}
			if !testExpression(t, got, tc.expected) {
				t.Errorf("got %v; want %v", got, tc.expected)
			}
		})
	}
}
func TestCommand(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected any
	}{
		{
			name:     "append",
			input:    "[9]",
			expected: 9,
		},
		{
			name:  "star",
			input: "[*9]",
			expected: prefixTest{
				operator: "*",
				operand:  9,
			},
		},
		{
			name:  "slash",
			input: "[/10]",
			expected: prefixTest{
				operator: "/",
				operand:  10,
			},
		},
		{
			name:  "arrow",
			input: "[7->94]",
			expected: infixTest{
				operator: "->",
				left:     7,
				right:    94,
			},
		},
		{
			name:     "oct",
			input:    "[oct]",
			expected: "oct",
		},
		{
			name:     "bksp",
			input:    "[bksp]",
			expected: "bksp",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLexer(tc.input)
			p := NewParser(&l)
			got, err := p.parseCommand()
			if err != nil {
				t.Errorf("error: %v; got %v; want %v", err, got, tc.expected)
			}
			if got == nil {
				t.Errorf("got %v; want %v", got, tc.expected)
			}
			if !testCommand(t, got, tc.expected) {
				t.Errorf("got %v; want %v", got, tc.expected)
			}
		})
	}
}
func TestCommands(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []any
	}{
		{
			name:     "append",
			input:    "[9]",
			expected: []any{9},
		},
		{
			name:  "star",
			input: "[*9]",
			expected: []any{prefixTest{
				operator: "*",
				operand:  9,
			}},
		},
		{
			name:  "slash",
			input: "[/10]",
			expected: []any{prefixTest{
				operator: "/",
				operand:  10,
			}},
		},
		{
			name:  "arrow",
			input: "[7->94]",
			expected: []any{infixTest{
				operator: "->",
				left:     7,
				right:    94,
			}},
		},
		{
			name:     "oct",
			input:    "[oct]",
			expected: []any{"oct"},
		},
		{
			name:     "bksp",
			input:    "[bksp]",
			expected: []any{"bksp"},
		},
		{
			name:  "complex1",
			input: "[10][/2][5->99][bksp]",
			expected: []any{
				10,
				prefixTest{
					operator: "/",
					operand:  2,
				},
				infixTest{
					operator: "->",
					left:     5,
					right:    99,
				},
				"bksp",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLexer(tc.input)
			p := NewParser(&l)
			got, err := p.ParseCommands()
			if err != nil {
				t.Errorf("error: %v; got %v; want %v", err, got, tc.expected)
			}
			if got == nil {
				t.Errorf("got %v; want %v", got, tc.expected)
			}
			if !testCommands(t, got, tc.expected) {
				t.Errorf("got %v; want %v", got, tc.expected)
			}
		})
	}
}

func TestPart1Eval(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{expected: 1, name: "1", input: "[9][oct][bksp]"},
		{expected: 2, name: "2", input: "[9][/2][/2]"},
		{expected: 4, name: "4", input: "[9][/2]"},
		{expected: 5, name: "5", input: "[9][oct][/2]"},
		{expected: 8, name: "8", input: "[9][*9][bksp]"},
		{expected: 9, name: "9", input: "[9]"},
		{expected: 9, name: "9", input: "[0->9]"},
		{expected: 808, name: "808", input: "[8][0][8][1->8]"},
		{expected: 16, name: "div", input: "[1][1][8][/7]"},
		{expected: 173, name: "oct1", input: "[1][2][3][oct]"},
		{expected: 255, name: "oct2", input: "[1][2][3][oct][oct]"},
		{expected: 11, name: "11", input: "[9][oct]"},
		{expected: 13, name: "13", input: "[9][oct][oct]"},
		{expected: 36, name: "36", input: "[9][/2][*9]"},
		{expected: 40, name: "40", input: "[9][*9][/2]"},
		{expected: 49, name: "49", input: "[9][9][/2]"},
		{expected: 81, name: "81", input: "[9][*9]"},
		{expected: 89, name: "89", input: "[9][*9][1->9]"},
		{expected: 99, name: "99", input: "[9][9]"},
		{expected: 119, name: "119", input: "[9][oct][9]"},
		{expected: 121, name: "121", input: "[9][*9][oct]"},
		{expected: 143, name: "143", input: "[9][9][oct]"},
		{expected: 729, name: "729", input: "[9][*9][*9]"},
		{expected: 819, name: "819", input: "[9][*9][9]"},
		{expected: 891, name: "891", input: "[9][9][*9]"},
		{expected: 999, name: "999", input: "[9][9][9]"},
		{expected: 8192, name: "4 digits", input: "[4][0][9][6][*2]"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := part1Eval(tc.input)
			if err != nil {
				t.Errorf("Eval returned err: %v", err)
			}
			if got != tc.expected {
				t.Errorf("Eval(%v) = %v; want %v", tc.input, got, tc.expected)
			}

		})
	}
}
func TestPart1(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected int
	}{
		{expected: 4268, name: "1", input: []string{
			"[9]",
			"[*9]",
			"[/2]",
			"[1->9]",
			"[oct]",
			"[bksp]",
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := part1(tc.input)
			if err != nil {
				t.Errorf("Eval returned err: %v", err)
			}
			if got != tc.expected {
				t.Errorf("Eval(%v) = %v; want %v", tc.input, got, tc.expected)
			}

		})
	}
}
func TestPart2(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected int
	}{
		{expected: 35332647, name: "1", input: []string{
			"[9]",
			"[*9]",
			"[/2]",
			"[1->9]",
			"[oct]",
			"[bksp]",
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := part2(tc.input)
			if err != nil {
				t.Errorf("Eval returned err: %v", err)
			}
			if got != tc.expected {
				t.Errorf("Eval(%v) = %v; want %v", tc.input, got, tc.expected)
			}

		})
	}
}
func TestMakeElements(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name: "given",
			input: []string{
				"[9]",
				"[*9]",
				"[/2]",
				"[1->9]",
				"[oct]",
				"[bksp]",
			},
			expected: []string{
				"[9][oct][bksp]",
				"[9][/2][/2]",
				"[9][/2]",
				"[9][oct][/2]",
				"[9][*9][bksp]",
				"[9]",
				"[9][oct]",
				"[9][oct][oct]",
				"[9][/2][*9]",
				"[9][*9][/2]",
				"[9][9][/2]",
				"[9][*9]",
				"[9][*9][1->9]",
				"[9][9]",
				"[9][oct][9]",
				"[9][*9][oct]",
				"[9][9][oct]",
				"[9][*9][*9]",
				"[9][*9][9]",
				"[9][9][*9]",
				"[9][9][9]",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := part1MakePrograms(tc.input)
			for _, exp := range tc.expected {
				if !slices.Contains(got, exp) {
					t.Errorf("could not find %v in %v", exp, got)
				}
			}

		})
	}
}
