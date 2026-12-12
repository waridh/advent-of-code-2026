package main

type TokenType int

const (
	TOKILLEGAL TokenType = iota
	EOF
	LBRACKET
	RBRACKET

	STAR
	SLASH
	ARROW

	TOKSYMBOL
	TOKINT
)

type Token struct {
	Literal string
	Type    TokenType
}

type Parser struct {
	l *Lexer
}

// Parameters:
//   - l :: an initialized lexer
func NewParser(l *Lexer) Parser {
	p := Parser{l: l}
	return p
}
