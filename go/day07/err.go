/* This file contains the error modeling for this
   day's advent of code
*/

package main

import "fmt"

type ErrParseIssue struct {
	Msg string
}

func (e ErrParseIssue) Error() string {
	return e.Msg
}

type ErrTargetNotFound struct {
	ID      ID
	Context string
}

func (e ErrTargetNotFound) Error() string {
	return fmt.Sprintf("could not find ID(%v) in %v", e.ID, e.Context)
}

type ErrIDMismatch struct {
	first  ID
	second ID
}

func (e ErrIDMismatch) Error() string {
	return fmt.Sprintf("ID mismatch: %v != %v", e.first, e.second)
}

type ErrEvaluationFailure struct {
	ID ID
}

func (e ErrEvaluationFailure) Error() string {
	return fmt.Sprintf("failed to evaluate %v", e.ID)
}
