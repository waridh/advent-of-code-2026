/* The goal of this file is to parse a string into a button.

   The way that parsing shall be done in this module is that
   it will try to parse from just inner expression of the
   button. There will be a top level that deals with the
   surrounding [].
*/

package main

import (
	"strconv"
	"strings"
)

func ParseButton(input string) (Button, bool) {
	expr, ok := unwrapButton(input)
	if !ok {
		return nil, ok
	}
	parsers := [...]func(string) (Button, bool){
		parseAppend,
		parseMult,
		parseDiv,
		parseConvert,
		parseOct,
		parseBksp,
	}
	for _, f := range parsers {
		v, ok := f(expr)
		if ok {
			return v, ok
		}
	}
	return nil, false
}

// Function that unwraps the [] from the button string for parsing
func unwrapButton(input string) (string, bool) {
	cleaned := strings.TrimSpace(input)
	if len(cleaned) < 2 {
		return input, false
	}
	if cleaned[0] != '[' || cleaned[len(cleaned)-1] != ']' {
		return input, false
	}
	return cleaned[1 : len(cleaned)-1], true
}

// Preconditions:
//   - The surrounding [] has been unwrapped from the button.
//
// Postconditions:
//   - When the `input` could be parsed into a Mult, returns
//     the corresponding Mult and true
//   - When the `input` could not be parsed into Mult, returns
//     the empty Mult and false
func parseMult(input string) (Button, bool) {
	cleaned := strings.TrimSpace(input)
	if len(cleaned) < 2 {
		return Mult{}, false
	}
	if cleaned[0] != '*' {
		return Mult{}, false
	}
	value, err := strconv.Atoi(cleaned[1:])
	if err != nil {
		return Mult{}, false
	}
	return Mult{value: value}, true
}

// Preconditions:
//   - The surrounding [] has been unwrapped from the button.
//
// Postconditions:
//   - When the `input` could be parsed into a Append, returns
//     the corresponding Append and true
//   - When the `input` could not be parsed into Append, returns
//     the empty Append and false
func parseAppend(input string) (Button, bool) {
	cleaned := strings.TrimSpace(input)
	if len(cleaned) < 1 {
		return Append{}, false
	}
	value, err := strconv.Atoi(cleaned)
	if err != nil {
		return Append{}, false
	}
	return Append{value: value}, true
}

// Preconditions:
//   - The surrounding [] has been unwrapped from the button.
//
// Postconditions:
//   - When the `input` could be parsed into a Div, returns
//     the corresponding Div and true
//   - When the `input` could not be parsed into Div, returns
//     the empty Div and false
func parseDiv(input string) (Button, bool) {
	cleaned := strings.TrimSpace(input)
	if len(cleaned) < 1 {
		return Div{}, false
	}
	if cleaned[0] != '/' {
		return Div{}, false
	}
	value, err := strconv.Atoi(cleaned[1:])
	if err != nil {
		return Div{}, false
	}
	return Div{value: value}, true
}

// Preconditions:
//   - The surrounding [] has been unwrapped from the button.
//
// Postconditions:
//   - When the `input` could be parsed into a Convert, returns
//     the corresponding Convert and true
//   - When the `input` could not be parsed into Convert, returns
//     the empty Convert and false
func parseConvert(input string) (Button, bool) {
	cleaned := strings.TrimSpace(input)
	splitted := strings.Split(cleaned, "->")
	if len(splitted) != 2 {
		return Convert{}, false
	}
	converted := make([]int, len(splitted))
	for i, v := range splitted {
		v2, err := strconv.Atoi(v)
		if err != nil {
			return Convert{}, false
		}
		converted[i] = v2
	}
	return Convert{from: converted[0], to: converted[1]}, true
}

func identifierMatches(input, match string) bool {
	return strings.EqualFold(strings.TrimSpace(input), strings.TrimSpace(match))
}

// function that parses the input into an Oct command. Returns (D, B) where B
// is true if the input could be parsed. The input
// should have it's surrounding [] stripped.
func parseOct(input string) (Button, bool) {
	return Oct{}, identifierMatches(input, "oct")
}

// function that parses the input into an Bksp command. Returns (D, B) where B
// is true if the input could be parsed. The input
// should have it's surrounding [] stripped.
func parseBksp(input string) (Button, bool) {
	return Bksp{}, identifierMatches(input, "bksp")
}
