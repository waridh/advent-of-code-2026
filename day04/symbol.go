// module for the symbol that are read from the input
package main

import "slices"

var ValidChar = []rune{'r', 'o', 'y', 'g', 'b', 'v', '?'}

func IsValidChar(char rune) bool {
	return slices.Contains(ValidChar, char)
}

func IsWildCard(char rune) bool {
	return char == '?'
}
