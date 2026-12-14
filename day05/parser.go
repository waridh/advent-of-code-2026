package main

import "fmt"

type TokenType string

const (
	TOKILLEGAL TokenType = "ILLEGAL"
	EOF        TokenType = "EOF"
	// pairs
	LBRACKET TokenType = "["
	RBRACKET TokenType = "]"
	// operators
	STAR  TokenType = "*"
	SLASH TokenType = "/"
	ARROW TokenType = "->"
	// value types
	TOKSYMBOL TokenType = "SYMB"
	TOKINT    TokenType = "INT"
)

type Token struct {
	Literal string
	Type    TokenType
}

// Representational Invariant:
//   - After producing the next command/expression, the parser shall move
//     to the next token that has not been parsed.
type Parser struct {
	currTok Token
	peekTok Token
	l       *Lexer
}

// Parameters:
//   - l :: an initialized lexer
func NewParser(l *Lexer) Parser {
	p := Parser{l: l}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.currTok = p.peekTok
	p.peekTok = p.l.NextToken()
}

// Precondition:
//   - The token stream is on the first character of the prefix expression
//
// Postcondition:
//   - The token stream is left on the next token that has not been read
func (p *Parser) parsePrefix() (*Prefix, error) {
	op := p.currTok
	p.nextToken()
	value, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, ErrParseFail{Msg: "found nil when expecting value"}
	}
	ret := Prefix{
		Token:    op,
		Operator: op.Literal,
		Operand:  value,
	}
	return &ret, nil
}

// Precondition:
//   - Token stream is currently on the left value
//   - The peek token is an infix operator
//
// Postcondition:
//   - The token stream is pointed to the next position that has not
//     been read yet.
func (p *Parser) parseInfix() (*Infix, error) {
	left, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	if left == nil {
		return nil, ErrParseFail{Msg: "found nil when expecting value"}
	}
	op := p.currTok
	p.nextToken()
	right, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	if right == nil {
		return nil, ErrParseFail{Msg: "found nil when expecting value"}
	}

	ret := Infix{
		Token:    op,
		Operator: op.Literal,
		Left:     left,
		Right:    right,
	}
	return &ret, nil
}

// Precondition:
//   - The token stream is on the first character of the expression
//
// Postcondition:
//   - The token stream is left at the next token outside the expression
func (p *Parser) parseValue() (Expression, error) {
	defer p.nextToken()
	switch p.currTok.Type {
	case TOKSYMBOL:
		return &Identifier{Token: p.currTok, Identifier: p.currTok.Literal}, nil
	case TOKINT:
		return NewIntLiteral(p.currTok)
	default:
		return nil, ErrParseFail{Msg: fmt.Sprintf("found token that is not a value: %v", p.currTok)}
	}
}

// Function that dispatches on the current token and parse the next
// expression.
func (p *Parser) parseExpression() (Expression, error) {
	switch p.currTok.Type {
	case STAR:
		fallthrough
	case SLASH:
		return p.parsePrefix()
	case TOKSYMBOL:
		fallthrough
	case TOKINT:
		if p.peekTok.Type == ARROW {
			// this is the infix case.
			return p.parseInfix()
		} else {
			return p.parseValue()
		}
	}
	return nil, ErrParseFail{Msg: fmt.Sprintf("could not dispatch on %v", p.currTok)}
}

// returns (nil, nil) when we reached the end of file, else returns
// the parsed command.
// Precondition:
//   - The token stream is set to [
//
// Postcondition:
//   - The token stream is set to the next one that has not been read
func (p *Parser) parseCommand() (*Command, error) {
	// start at the current token; need to increment to the next valid state after done
	firstTok := p.currTok
	if firstTok.Type == EOF {
		return nil, nil
	}
	if firstTok.Type != LBRACKET {
		return nil, ErrParseFail{Msg: "command expects ["}
	}
	p.nextToken()
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if expr == nil {
		return nil, ErrParseFail{Msg: "parsed nil expression"}
	}
	if p.currTok.Type != RBRACKET {
		return nil, ErrParseFail{Msg: "] not found after parsed expression"}
	}
	defer p.nextToken()
	ret := Command{
		Token:      firstTok,
		Expression: expr,
	}
	return &ret, nil
}

func (p *Parser) ParseCommands() ([]Command, error) {
	commands := []Command{}
	for p.currTok.Type != EOF {
		cmd, err := p.parseCommand()
		if err != nil {
			return nil, err
		}
		if cmd == nil {
			break
		}
		commands = append(commands, *cmd)
	}
	return commands, nil
}
