/* this file provides the type for the square grid used in this day.
 */

package main

import (
	"advent-of-code-2026/internal/set"
	"fmt"
	"strings"
)

// One of the invariant of this type is that there is an equal number
// of rows and columns
type Grid struct {
	grid [][]int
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

// expecting size to be a positive integer
func NewGridWithSize(size int) Grid {
	if size < 0 {
		panic("buffer: negative size")
	}
	grid := make([][]int, size)
	// using a backing array for faster alloc
	backing := make([]int, size*size)
	for i := range grid {
		grid[i] = backing[i*size : ((i + 1) * size)]
	}
	return Grid{grid: grid}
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

	fmt.Printf("%v", elaborate)

	if len(elaborate) == 1 {
		grid := NewGridWithSize(1)
		for k, _ := range elaborate {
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

	fmt.Printf("\ncorners:\n\t%v\nedges:\n\t%v\nbodies:\n\t%v", corners, edges, bodies)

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

	// 4. populate one corner (top left)
	var tl int
	for k := range corners.All() {
		tl = k
		break
	}
	grid.Set(0, 0, tl)
	placed.Insert(tl)

	// 5. populate a row from the corner (move right from corner)
	{
		row := 0
		for i := 1; i < grid.Len()-1; i++ {
			prevIdx := i - 1
			if prevIdx < 0 {
				panic("we got negative index")
			}

			prevVal := grid.Get(row, prevIdx)
			currVal, ok := findNextUnplacedConnection(elaborate, placed, edges, prevVal)
			if !ok {
				return Grid{}, ErrParseFailure{
					Msg: fmt.Sprintf("Missing edge; no connection for %v", prevVal),
				}
			}
			grid.Set(row, i, currVal)
			placed.Insert(currVal)
		}
	}

	var tr int
	{
		trM1 := grid.Get(0, grid.Len()-2)
		var ok bool
		tr, ok = findNextUnplacedConnection(elaborate, placed, corners, trM1)
		if !ok {
			return Grid{}, ErrParseFailure{
				Msg: fmt.Sprintf("Missing corner; no connection for %v", trM1),
			}
		}
		grid.Set(0, grid.Len()-1, tr)
		placed.Insert(tr)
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
			grid.Set(row, 0, rowHead)
			placed.Insert(rowHead)

			// here is where we fill in the body rows
			for col := 1; col < tailIdx; col++ {
				// l := grid.Get(col-1, row)
				// u := grid.Get(col, row-1)
			}

			// here, we fill in the edge
			prevTail := grid.Get(prevRow, tailIdx)
			rowTail, ok := findNextUnplacedConnection(elaborate, placed, edges, prevTail)
			if !ok {
				return Grid{}, ErrParseFailure{
					Msg: fmt.Sprintf("Missing edge; no connection for %v", prevTail),
				}
			}
			grid.Set(row, tailIdx, rowTail)
		}
	}
	// TODO: Add a function that computes the corner connected to an edge
	var bl int
	var br int
	{
		lastRow := grid.Len() - 1
		blM1 := grid.Get(lastRow-1, 0)
		var ok bool
		bl, ok = findNextUnplacedConnection(elaborate, placed, corners, blM1)
		if !ok {
			return Grid{}, ErrParseFailure{
				Msg: fmt.Sprintf("Missing corner; no connection for %v", blM1),
			}
		}
		grid.Set(lastRow, 0, bl)
		placed.Insert(bl)

		// 5. populate a row from the corner (move right from corner)
		{
			for i := 1; i < grid.Len()-1; i++ {
				prevIdx := i - 1
				if prevIdx < 0 {
					panic("we got negative index")
				}

				prevVal := grid.Get(lastRow, prevIdx)
				currVal, ok := findNextUnplacedConnection(elaborate, placed, edges, prevVal)
				if !ok {
					return Grid{}, ErrParseFailure{
						Msg: fmt.Sprintf("Missing edge; no connection for %v", prevVal),
					}
				}
				grid.Set(lastRow, i, currVal)
				placed.Insert(currVal)
			}
		}

		{
			found := false
			brM1 := grid.Get(lastRow, grid.Len()-2)
			fmt.Printf("\n\nfound value: %v\n\n", brM1)
			s := elaborate[brM1]
			for c := range corners.All() {
				if s.Contains(c) {
					br = c
					found = true
					break
				}
			}
			if !found {
				return Grid{}, ErrParseFailure{
					Msg: fmt.Sprintf("Missing corner; no connection for %v", brM1),
				}
			}
			grid.Set(lastRow, grid.Len()-1, br)
			placed.Insert(br)
		}
	}

	return grid, nil
}
