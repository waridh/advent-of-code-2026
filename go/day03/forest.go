// module that provides the
package main

import (
	"fmt"
	"strings"
)

// Representation of the forest as a struct. The forest pattern is a slice of string
// where the strings are the rows and the runes of the string are the cols.
//
// Representational invariant:
//
//   - every row has the same length
type Forest []string

const TreeSymbol = '#'
const GroundSymbol = '.'

func NewForest(f string) (Forest, error) {
	// the only thing that would get out of sync would be the length of the string
	lines := strings.Split(strings.TrimSpace(f), "\n")
	if len(lines) == 0 {
		return Forest{}, nil
	}
	firstLen := len(strings.TrimSpace(lines[0]))
	forest := []string{}

	for _, v := range lines {
		if firstLen != len(v) {
			return nil, ErrBadForest{reason: fmt.Sprintf("wrong length, expecting %d, found %d", firstLen, len(v))}
		}
		cleaned := strings.TrimSpace(v)
		for _, x := range cleaned {
			if x != TreeSymbol && x != GroundSymbol {
				return nil, ErrBadForest{reason: fmt.Sprintf("found invalid character: %c, expect either %c or %c", x, TreeSymbol, GroundSymbol)}
			}
		}
		forest = append(forest, cleaned)
	}

	return Forest(forest), nil
}

// returns the number of rows
func (f Forest) Rows() uint {
	return uint(len(f))
}

// returns the number of columns
func (f Forest) Cols() uint {
	if len(f) == 0 {
		return 0
	} else {
		return uint(len(f[0]))
	}
}

// Precondition:
//   - index must be in bound
func (f Forest) At(row, col uint) byte {
	return f[row][col]
}

// Precondition:
//   - index must be in bound
func (f Forest) IsTree(row, col uint) bool {
	return f.At(row, col) == TreeSymbol
}

// Precondition:
//   - index must be in bound
func (f Forest) IsGround(row, col uint) bool {
	return f.At(row, col) == GroundSymbol
}
