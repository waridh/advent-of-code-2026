package main

import (
	"fmt"
	"strconv"
)

// the interface used to make the sum type of the members of the AST.
type Node interface {
	TokenLiteral() string
}

type Command struct {
	Token      Token
	Expression Expression
}

type Expression interface {
	isExpression()
}

type Identifier struct {
	Token      Token
	Identifier string
}

func (o Identifier) TokenLiteral() string {
	return o.Token.Literal
}
func (Identifier) isExpression() {}

type IntLiteral struct {
	Token Token
	Value int
}

func NewIntLiteral(tok Token) (*IntLiteral, error) {
	v, err := strconv.Atoi(tok.Literal)
	if err != nil {
		return nil, ErrParseFail{
			Msg: fmt.Sprintf("failed to parse `IntLiteral`, got %v", tok.Literal),
		}
	}
	return &IntLiteral{
		Token: tok,
		Value: v,
	}, nil
}

func (o IntLiteral) TokenLiteral() string {
	return o.Token.Literal
}
func (IntLiteral) isExpression() {}

type Infix struct {
	Token    Token
	Left     Expression
	Right    Expression
	Operator string
}

func (Infix) isExpression() {}
func (o Infix) TokenLiteral() string {
	return o.Token.Literal
}

type Prefix struct {
	Token    Token
	Operator string
	Operand  Expression
}

func (Prefix) isExpression() {}
func (o Prefix) TokenLiteral() string {
	return o.Token.Literal
}
