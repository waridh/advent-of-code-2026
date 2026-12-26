/* This file contains the error modeling for this
   day's advent of code
*/

package main

type ErrParseIssue struct {
	Msg string
}

func (e ErrParseIssue) Error() string {
	return e.Msg
}
