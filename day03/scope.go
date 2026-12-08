package main

// Representational Invariant:
//   - the square size fits in the forest.
//   - tilt must be smaller than (size - 1)
type SquareScope struct {
	f    Forest
	size uint
	tilt uint
}

func NewSquareScope(f Forest, s, tilt uint) (SquareScope, error) {
	if s > uint(f.Cols()) || s > uint(f.Rows()) || tilt >= (s-1) {
		return SquareScope{}, ErrBadSquareScope
	}
	return SquareScope{f: f, size: s, tilt: tilt}, nil
}

func (ss SquareScope) Rows() uint {
	return uint(ss.f.Rows()) - ss.size + 1
}

// returns the number of cols that the scope could move through
func (ss SquareScope) Cols() uint {
	return uint(ss.f.Cols()) - ss.size + 1
}

// Precondition:
//   - index must be in bound
func (ss SquareScope) IsArtificial(row, col uint) bool {
	var tl, tr, bl, br bool
	ssSize := ss.size - 1
	tilt := ss.tilt

	tl = ss.f.IsTree(row, col+tilt)
	tr = ss.f.IsTree(row+ssSize-tilt, col)
	bl = ss.f.IsTree(row+tilt, col+ssSize)
	br = ss.f.IsTree(row+ssSize, col+ssSize-tilt)
	return tl && tr && bl && br
}
