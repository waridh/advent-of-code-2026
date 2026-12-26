/* this file provides the type for the square grid used in this day.
 */

package main

import (
	"advent-of-code-2026/internal/set"
	"fmt"

	"slices"
	"strings"
)

// One of the invariant of this type is that there is an equal number
// of rows and columns
type Grid struct {
	grid [][]int
}

func (g Grid) Equal(other Grid) bool {
	if g.Len() != other.Len() {
		return false
	}
	for i := range g.Len() {
		for j := range g.Len() {
			ours := g.Get(i, j)
			theirs := other.Get(i, j)
			if ours != theirs {
				return false
			}
		}
	}
	return true
}

func (g Grid) Len() int {
	return len(g.grid)
}

func (g *Grid) Set(row, col, value int) {
	g.grid[row][col] = value
}

func (g *Grid) Get(row, col int) int {
	return g.grid[row][col]
}

func (g *Grid) Reflect() {
	for _, row := range g.grid {
		slices.Reverse(row)
	}
}

// mutating method that rotates the current grid clockwise by 90 degrees
func (g *Grid) Clockwise() {
	var hlim int
	if g.Len()%2 == 0 {
		hlim = g.Len() / 2
	} else {
		hlim = (g.Len() / 2) + 1
	}
	vlim := g.Len() / 2
	bound := g.Len() - 1

	for row := range vlim {
		for col := range hlim {
			var points [4][2]int
			var values [4]int

			points[0] = [2]int{row, col}
			points[1] = [2]int{col, bound - row}
			points[2] = [2]int{bound - row, bound - col}
			points[3] = [2]int{bound - col, row}

			for i, coord := range points {
				values[i] = g.Get(coord[0], coord[1])
			}

			for i := range len(points) - 1 {
				nextPoint := points[i+1]
				g.Set(nextPoint[0], nextPoint[1], values[i])
			}
			g.Set(points[0][0], points[0][1], values[len(values)-1])
		}
	}

}

func (g Grid) FindCoord(value int) ([2]int, bool) {
	for row := range g.Len() {
		for col := range g.Len() {
			if g.Get(row, col) == value {
				return [2]int{row, col}, true
			}
		}
	}
	var ret [2]int
	return ret, false
}

// expecting size to be a positive integer
func NewGridWithSize(size int) Grid {
	if size < 0 {
		panic("buffer: negative size")
	}
	grid := make([][]int, size)
	for i := range grid {
		grid[i] = make([]int, size)
	}
	return Grid{grid: grid}
}

// input should be a square 2-D array; meaning that every inner slice should
// have the same length as the outer slice.
func NewFromSlice(input [][]int) Grid {
	expectedSize := len(input)
	grid := NewGridWithSize(expectedSize)
	for i, row := range input {
		for j, cell := range row {
			grid.Set(i, j, cell)
		}
	}
	return grid
}

func (g Grid) Format(f fmt.State, verb rune) {
	if !f.Flag('+') {
		size := g.Len()
		fmt.Fprintf(f, "Grid(%vx%v)", size, size)
		return
	}
	var sb strings.Builder
	for r, row := range g.grid {
		if r > 0 {
			sb.WriteByte('\n')
		}
		for c, col := range row {
			if c > 0 {
				sb.WriteByte(' ')
			}
			fmt.Fprintf(&sb, "%v", col)
		}
	}
	fmt.Fprint(f, sb.String())
}

func CreateIfNot[T comparable, S any](m map[T]S, key T, cons func() S) {
	if _, ok := m[key]; !ok {
		m[key] = cons()
	}
}
func addToSet[T comparable](s *set.Set[T], exclude T, rest ...T) {
	for _, r := range rest {
		if r != exclude {
			s.Insert(r)
		}
	}
}

func appendElaboration(m map[int]set.Set[int], key int, rest ...int) {
	CreateIfNot(m, key, func() set.Set[int] {
		return set.New[int]()
	})
	s := m[key]
	addToSet(&s, key, rest...)
	m[key] = s
}

// TODO: Having a set difference operation would simplify this

// this function finds the next cell that is connected to the current
// cell that has not been placed yet. It takes elaborated, which is a
// map of all the cells and a
// set of other cells that the current cell is connected to. It also
// takes placed, which is a set of the cells that have already been
// placed. The `pool` set is the set of cells that could be queried from
func findNextUnplacedConnection(elaborated map[int]set.Set[int], placed set.Set[int], pool set.Set[int], current int) (int, bool) {
	// over all the edges, find the one that is connected
	for c := range pool.All() {
		s := elaborated[c]
		if s.Contains(current) && !placed.Contains(c) {
			return c, true
		}
	}
	return current, false
}

func GridFromConnection(connections []Connection) (Grid, error) {
	// 1. elaborate the connection so all nodes have a list of all the
	//    other nodes that it is connected to
	elaborate := make(map[int]set.Set[int])

	for _, c := range connections {
		// dealing with root
		appendElaboration(elaborate, c.root, c.others...)

		// dealing with the rest
		for _, o := range c.others {
			appendElaboration(elaborate, o, c.root)
		}
	}

	if len(elaborate) == 1 {
		grid := NewGridWithSize(1)
		for k := range elaborate {
			grid.Set(0, 0, k)
		}
		return grid, nil
	}

	// 2. Classify the elaborated connections
	corners := set.New[int]()
	edges := set.New[int]()
	bodies := set.New[int]()
	var classifyError []int

	for k, v := range elaborate {
		switch v.Len() {
		case 2:
			corners.Insert(k)
		case 3:
			edges.Insert(k)
		case 4:
			bodies.Insert(k)
		default:
			classifyError = append(classifyError, k)
		}
	}

	if len(classifyError) != 0 {
		return Grid{}, ErrParseFailure{
			Msg: fmt.Sprintf("the following keys are not corners, edges or body: %v", classifyError),
		}
	}

	// 3. Build grid with right size based on classification
	sideLength := (edges.Len() / 4) + 2
	grid := NewGridWithSize(sideLength)
	placed := set.New[int]()

	// clearing out the edge cases
	switch grid.Len() {
	case 0:
		return grid, nil
	case 1:
		for k := range elaborate {
			grid.Set(0, 0, k)
		}
		return grid, nil
	case 2:
		idx := 0
		for k := range corners.All() {
			row, col := idx/2, idx%2
			grid.Set(row, col, k)
			idx++
		}
		return grid, nil
	}

	// local mutation helper functions
	var gridInsert func(row int, col int, value int)
	gridInsert = func(row int, col int, value int) {
		grid.Set(row, col, value)
		placed.Insert(value)
	}

	// helper funcion that builds the edge from a left corner. That
	// left corner must already be placed for this function to operate
	// correctly.
	var insertHorizontalEdgeFromLC func(row int) error
	insertHorizontalEdgeFromLC = func(row int) error {
		for i := 1; i < grid.Len()-1; i++ {
			prevIdx := i - 1
			if prevIdx < 0 {
				panic("we got negative index")
			}

			prevVal := grid.Get(row, prevIdx)
			currVal, ok := findNextUnplacedConnection(elaborate, placed, edges, prevVal)
			if !ok {
				return ErrParseFailure{
					Msg: fmt.Sprintf("Missing edge; no connection for %v", prevVal),
				}
			}
			gridInsert(row, i, currVal)
		}
		return nil
	}

	var insertRightCorner func(row int) error
	insertRightCorner = func(row int) error {
		c := grid.Get(row, grid.Len()-2)
		tr, ok := findNextUnplacedConnection(elaborate, placed, corners, c)
		if !ok {
			return ErrParseFailure{
				Msg: fmt.Sprintf("Missing corner; no connection for %v", c),
			}
		}
		gridInsert(row, grid.Len()-1, tr)
		return nil
	}

	var insertBodyRow func(row int) error
	insertBodyRow = func(row int) error {
		if row < 1 {
			return ErrParseFailure{
				Msg: fmt.Sprintf("row < 1; found %v", row),
			}
		}
		tailIdx := grid.Len() - 1
		prevRow := row - 1
		// here is where we fill in the body rows
		for col := 1; col < tailIdx; col++ {
			l := grid.Get(row, col-1)
			u := grid.Get(prevRow, col)

			found := false
			for b := range bodies.All() {
				s := elaborate[b]
				if s.Contains(l) && s.Contains(u) && !placed.Contains(b) {
					gridInsert(row, col, b)
					found = true
					break
				}
			}
			if !found {
				return ErrParseFailure{
					Msg: fmt.Sprintf("could not find connection for %v and %v\n", l, u),
				}
			}
		}

		return nil
	}

	// 4. populate one corner (top left)
	{
		var tl int
		for k := range corners.All() {
			tl = k
			break
		}
		gridInsert(0, 0, tl)
	}

	// 5. populate a row from the corner (move right from corner)
	if err := insertHorizontalEdgeFromLC(0); err != nil {
		var zero Grid
		return zero, err
	}
	if err := insertRightCorner(0); err != nil {
		var zero Grid
		return zero, err
	}

	// 6. grow the left edge by one
	// 7. dynamic part, use the left edge/ele and the row above
	//    to compute what the current cell should be
	// 8. if the left edge hit a corner again, just build
	//    the rest of the row using the same algorithm
	//    as the top.
	{
		tailIdx := grid.Len() - 1
		// first, we need to iterate over all the rows that
		// are not at the border
		for row := 1; row < grid.Len()-1; row++ {
			prevRow := row - 1
			prevFirst := grid.Get(prevRow, 0)
			rowHead, ok := findNextUnplacedConnection(elaborate, placed, edges, prevFirst)
			if !ok {
				return Grid{}, ErrParseFailure{
					Msg: fmt.Sprintf("Missing edge; no connection for %v", prevFirst),
				}
			}
			gridInsert(row, 0, rowHead)

			// here is where we fill in the body rows
			if err := insertBodyRow(row); err != nil {
				var zero Grid
				return zero, err
			}

			// here, we fill in the edge
			prevTail := grid.Get(prevRow, tailIdx)
			rowTail, ok := findNextUnplacedConnection(elaborate, placed, edges, prevTail)
			if !ok {
				return Grid{}, ErrParseFailure{
					Msg: fmt.Sprintf("Missing edge; no connection for %v", prevTail),
				}
			}
			gridInsert(row, tailIdx, rowTail)
		}
	}

	{
		lastRow := grid.Len() - 1

		blM1 := grid.Get(lastRow-1, 0)
		bl, ok := findNextUnplacedConnection(elaborate, placed, corners, blM1)
		if !ok {
			return Grid{}, ErrParseFailure{
				Msg: fmt.Sprintf("Missing corner; no connection for %v", blM1),
			}
		}
		gridInsert(lastRow, 0, bl)

		// 5. populate a row from the corner (move right from corner)
		if err := insertHorizontalEdgeFromLC(lastRow); err != nil {
			var zero Grid
			return zero, err
		}

		if err := insertRightCorner(lastRow); err != nil {
			var zero Grid
			return zero, err
		}
	}

	// verify the grid
	{
		cornerIdx := grid.Len() - 1
		for _, i := range []int{0, cornerIdx} {
			for _, j := range []int{0, cornerIdx} {
				c := grid.Get(i, j)
				if !corners.Contains(c) {
					var zero Grid
					return zero, ErrParseFailure{
						Msg: fmt.Sprintf("found corner that is not a corner: %v @ %v, %v", c, i, j),
					}
				}
			}
		}
		// horizontal iteration
		for _, i := range []int{0, cornerIdx} {
			for j := 1; j < cornerIdx; j++ {
				e := grid.Get(i, j)
				if !edges.Contains(e) {
					var zero Grid
					return zero, ErrParseFailure{
						Msg: fmt.Sprintf("found edge that is not an edge: %v @ %v, %v", e, i, j),
					}
				}
			}
		}
		// vertical iteration
		for i := 1; i < cornerIdx; i++ {
			for _, j := range []int{0, cornerIdx} {
				e := grid.Get(i, j)
				if !edges.Contains(e) {
					var zero Grid
					return zero, ErrParseFailure{
						Msg: fmt.Sprintf("found edge that is not an edge: %v @ %v, %v", e, i, j),
					}
				}
			}
		}
		// bodies
		for i := 1; i < cornerIdx; i++ {
			for j := 1; j < cornerIdx; j++ {
				b := grid.Get(i, j)
				if !bodies.Contains(b) {
					var zero Grid
					return zero, ErrParseFailure{
						Msg: fmt.Sprintf("found body that is not a body: %v @ %v, %v", b, i, j),
					}
				}
			}
		}

	}

	return grid, nil
}
