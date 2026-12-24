/* this file provides the type for the square grid used in this day.
 */

package main

type Grid struct {
	grid [][]int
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

func GridFromConnection(connections []Connection) (Grid, error) {
	// 1. elaborate the connection so all nodes have a list of all the
	//    other nodes that it is connected to
	// 2. Classify the elaborated connections
	// 3. Build grid with right size based on classification
	// 4. populate the corners
	// 5. populate the edges
	// 6. populate the body
	grid := NewGridWithSize(0)
	return grid, nil
}
