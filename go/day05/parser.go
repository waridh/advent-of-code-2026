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

// Preconditions:
//   - The surrounding [] has been unwrapped from the button.
//
// Postconditions:
//   - When the `input` could be parsed into a Mult, returns
//     the corresponding Mult and true
//   - When the `input` could not be parsed into Mult, returns
//     the empty Mult and false
func parseMult(input string) (Mult, bool) {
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
func parseAppend(input string) (Append, bool) {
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
