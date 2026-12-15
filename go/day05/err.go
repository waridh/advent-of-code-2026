package main

import "fmt"

type ErrParseFail struct {
	Msg string
}

func (e ErrParseFail) Error() string {
	return e.Msg
}

type ErrCommandNil struct {
	Type string
}

func (e ErrCommandNil) Error() string {
	return fmt.Sprintf("Got nil; want %v", e.Type)
}

type ErrExpressionNil struct {
	Type string
}

func (e ErrExpressionNil) Error() string {
	return fmt.Sprintf("Got nil; want %v", e.Type)
}

type ErrEvalFail struct {
	Msg string
}

func (e ErrEvalFail) Error() string {
	return e.Msg
}
