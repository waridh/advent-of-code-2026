package main

import (
	"strings"
)

// Representational Invariant:
//   - only the valid characters of roygbv? are present
type Line string

func NewLine(raw string) (Line, error) {
	trimmed := strings.TrimSpace(raw)
	for _, c := range trimmed {
		if !IsValidChar(c) {
			return "", ErrBadLine{line: raw}
		}
	}
	return Line(trimmed), nil
}

func (l Line) Len() uint {
	return uint(len(l))
}
