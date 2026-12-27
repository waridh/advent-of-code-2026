/* This part is just a constraint solver. The vision from SICP Ch3 is that we
   can make objects that are connected to other objects. It will be like nodes
   connected together in an evaluation graph.

   The things that we need to solve are:
   - modeling the nodes
   - parsing the inputs to nodes
   - preventing cycles during evaluation

   The way that we should solve the problem is to have a type for the
   expressions, and then having a way for
*/

package main

import (
	"advent-of-code-2026/internal/aoc"
	"bufio"
	"fmt"
	"iter"
	"os"
)

func solution(input iter.Seq2[string, error], target ID) ([2]int, error) {
	constraints, err := ParseLines(input)
	if err != nil {
		var zero [2]int
		return zero, err
	}
	return constraints.Eval(target)
}

func part1(input iter.Seq2[string, error]) ([2]int, error) {
	constraints, err := ParseLines(input)
	if err != nil {
		var zero [2]int
		return zero, err
	}
	return constraints.Eval("SHOVEL")
}
func part2(input iter.Seq2[string, error]) ([2]int, error) {
	/* What would I like to do to solve this?
	   1.  Convert acyclic directed graph approach into a generalized graph.
	   1.a log where all IDs are used
	   2.  prevent cycles by keeping track of evaluation paths that we have traversed
	   3.  Compute solution by following the graph.
	*/
	return solution(input, "X")
}

func readInput(path string) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		file, err := os.Open(path)
		if err != nil {
			yield("", err)
			return
		}
		defer file.Close()

		buf := bufio.NewScanner(file)
		for buf.Scan() {
			if !yield(buf.Text(), nil) {
				return
			}
		}
		if err := buf.Err(); err != nil {
			yield("", err)
			return
		}
	}
}
func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "need file path\n")
		os.Exit(1)
	}
	source := os.Args[1]
	if exists, err := aoc.FileExists(source); err != nil || !exists {
		fmt.Fprintf(os.Stderr, "%s is not a file\n", source)
		os.Exit(1)
	}
	input := readInput(source)

	part1Res, err := part1(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to evaluate input: %v", err)
		os.Exit(2)
	}
	fmt.Printf("%v,%v\n", part1Res[0], part1Res[1])
	part2Res, err := part2(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to evaluate input: %v", err)
		os.Exit(2)
	}
	fmt.Printf("%v,%v\n", part2Res[0], part2Res[1])

}
