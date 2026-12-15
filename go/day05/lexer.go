package main

import "strings"

// Fields:
//   - `input` :: The input string to the lexer
//   - `position` :: The position in the input that the lexer is at
//   - `readPosition` :: A moving pointer allows for lookahead
//   - `ch` :: The byte from the input that `position` is currently pointing to
//
// Representational Invariant:
//   - after operations, the `position` and `ch` is left at an unread state
//   - an active pointer has `readPosition` at a higher value than `position`
//
// Representations:
//   - When the `Lexer` is no longer active, `ch` is set to 0 and `position`
//     and `readPosition` are equal or the readPosition is less than
//   - Reading beyond the input makes `ch` 0. 0 Acts as the sentinel.
type Lexer struct {
	input        string
	position     int
	readPosition int
	ch           byte
}

// returns true if `b` is a letter
func isLetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isDigit(b byte) bool {
	return (b >= '0' && b <= '9')
}

// checks if the input byte is a valid character for a symbol
func isSymbolChar(b byte) bool {
	return isLetter(b) || isDigit(b)
}

func NewLexer(input string) Lexer {
	l := Lexer{input: input, position: -1}
	l.readChar()
	return l
}

// increments the lexer
func (l *Lexer) readChar() {
	// need to end if we we done
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		// regular case is that the next char is loaded and the pointers are updated
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition++
}

// read the next char
func (l Lexer) peekChar() byte {
	if l.readPosition >= len(l.input) {
		return 0
	}
	return l.input[l.readPosition]
}

func makeSingleRetTok(t Token) func(*Lexer) Token {
	return func(l *Lexer) Token {
		l.readChar()
		return t
	}
}

// you call this
func handleDash(l *Lexer) Token {
	if l.ch != '-' {
		return Token{Literal: string(l.ch), Type: TOKILLEGAL}
	} else if l.peekChar() == '>' {
		return l.readArrow()
	} else {
		return Token{Literal: string([]byte{l.ch, l.peekChar()}), Type: TOKILLEGAL}
	}
}

// the value of the map is a function that returns the corresponding
// token that is lexed from the lexer. The function is responsible
// for putting the lexer in the next valid read position. The key
// is the first character of token being parsed
var singleCharDispatch = map[byte]func(*Lexer) Token{
	0:   makeSingleRetTok(Token{Literal: "", Type: EOF}),
	'[': makeSingleRetTok(Token{Literal: "[", Type: LBRACKET}),
	']': makeSingleRetTok(Token{Literal: "]", Type: RBRACKET}),
	'*': makeSingleRetTok(Token{Literal: "*", Type: STAR}),
	'/': makeSingleRetTok(Token{Literal: "/", Type: SLASH}),
	'-': handleDash,
}

func hasSingleCharDispatch(b byte) bool {
	_, ok := singleCharDispatch[b]
	return ok
}

func applySingleCharDispatch(l *Lexer) Token {
	if v, ok := singleCharDispatch[l.ch]; ok {
		return v(l)
	} else {
		return Token{Literal: string(l.ch), Type: TOKILLEGAL}
	}
}

var charPredicateDispatch = []struct {
	predicate func(byte) bool
	nextToken func(*Lexer) Token
}{
	{
		predicate: hasSingleCharDispatch,
		nextToken: applySingleCharDispatch,
	},
	{
		predicate: isLetter,
		nextToken: func(l *Lexer) Token {
			return l.readSymbol()
		},
	},
	{
		predicate: isDigit,
		nextToken: func(l *Lexer) Token {
			return l.readNumber()
		},
	},
}

func (l Lexer) isNull() bool {
	return l.ch == 0
}

func (l *Lexer) readSymbol() Token {
	// we see a letter, we are going to keep going until we hit ]
	// or we cannot read anymore
	if l.isNull() {
		return Token{Type: TOKILLEGAL}
	}
	var sb strings.Builder
	// want to write a function that controls when we are done with the symbol
	for ; isSymbolChar(l.ch); l.readChar() {
		sb.WriteByte(l.ch)
	}
	return Token{Literal: sb.String(), Type: TOKSYMBOL}
}
func (l *Lexer) readNumber() Token {
	// we see a letter, we are going to keep going until we hit ]
	// or we cannot read anymore
	var sb strings.Builder
	invalid := false
	// want to write a function that controls when we are done with the symbol
	for ; !(l.ch == ' ' || l.ch == ']' || l.ch == '-' || l.ch == 0); l.readChar() {
		if !isDigit(l.ch) {
			invalid = true
		}
		sb.WriteByte(l.ch)
	}
	var tokType TokenType
	if invalid {
		tokType = TOKILLEGAL
	} else {
		tokType = TOKINT
	}
	return Token{Literal: sb.String(), Type: tokType}
}

// token level function that reads the current position as an arrow.
func (l *Lexer) readArrow() Token {
	for range 2 {
		l.readChar()
	}
	return Token{Literal: "->", Type: ARROW}
}

func (l *Lexer) NextToken() Token {
	for _, val := range charPredicateDispatch {
		if val.predicate(l.ch) {
			return val.nextToken(l)
		}
	}
	return Token{Literal: string(l.ch), Type: TOKILLEGAL}
}
