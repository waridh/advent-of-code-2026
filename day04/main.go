// Notes:
//   - an edge case that we should think about is if the instruction
//     would be cut off.
package main

// function that tests if the pattern is valid at the index on the line
// returns true when the index is out of range or when the values that
// lines up between the pattern and the line are matching
func hasPatternMatch(pattern []rune, line Line, index uint) bool {
	if index >= line.Len() {
		return true
	}
	return false
}

// the implementation for part 1. Operates on a single line.
// Notes:
//   - The instruction is going to get cut off automatically.
//   - there is a wildcard value
func Part1(raw string) (uint, error) {
	line, err := NewLine(raw)
	if err != nil {
		return 0, err
	}
	for i := range line.Len() {
	Next:
		pattern := line[:i]
		for jump := uint(0); jump < line.Len(); jump += uint(len(pattern)) {
			for compareIdx := jump; compareIdx < jump+uint(len(pattern)); compareIdx++ {
			}
		}
	}
	return line.Len(), nil
}
func main() {

}
