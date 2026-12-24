// day 5 has to do with writing an interpreter; a small one without
// conditionals.
package main

import (
	"advent-of-code-2026/internal/aoc"
	"advent-of-code-2026/internal/stack"
	"fmt"
	"iter"
	"os"
	"slices"
	"strings"
)

type Part int

const (
	Part1 Part = iota
	Part2
)

type Part1Arena iter.Seq[[]string]

// Product returns a lazy iterator yielding all Cartesian product tuples
// formed by picking one element from each input slice.
func product[T any](pools ...[]T) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		// Edge case: 0 pools yields a single empty tuple (matches Python's itertools.product())
		if len(pools) == 0 {
			yield([]T{})
			return
		}
		// Edge case: any empty pool makes the entire Cartesian product empty
		for _, pool := range pools {
			if len(pool) == 0 {
				return
			}
		}

		indices := make([]int, len(pools))
		current := make([]T, len(pools))

		for {
			// Populate the current tuple from active indices
			for i, idx := range indices {
				current[i] = pools[i][idx]
			}

			// Clone before yielding so callers storing results don't get mutated slices
			if !yield(slices.Clone(current)) {
				return
			}

			// Advance the odometer from right to left
			step := len(pools) - 1
			for step >= 0 {
				indices[step]++
				if indices[step] < len(pools[step]) {
					break
				}
				indices[step] = 0
				step--
			}
			if step < 0 {
				break
			}
		}
	}
}

// Concat lazily yields all elements from each sequence in order.
func seqConcat[T any](seqs ...iter.Seq[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, seq := range seqs {
			for v := range seq {
				if !yield(v) {
					return
				}
			}
		}
	}
}

func part1Sequences(elements []Button) iter.Seq[[]Button] {
	var ret []iter.Seq[[]Button]
	// we are getting the permutation
	var pool [][]Button
	for range 3 {
		pool = append(pool, elements)
		// outer loop goes over the choose size
		ret = append(ret, product(pool...))
	}
	return seqConcat(ret...)
}

func parseButtons(inputs []string) ([]Button, error) {
	buttons := make([]Button, len(inputs))
	for i, v := range inputs {
		button, ok := ParseButton(v)
		if !ok {
			return nil, ErrParseFail{Msg: fmt.Sprintf("could not parse %v into a Button", v)}
		}
		buttons[i] = button
	}
	return buttons, nil
}

type empty struct{}

func part1(elements []string) (int, error) {
	buttons, err := parseButtons(elements)
	if err != nil {
		return 0, err
	}
	acc := 0
	seen := map[int]empty{}
	for vs := range part1Sequences(buttons) {
		res := Eval(vs, 0)
		if _, exists := seen[res]; exists {
		} else {
			acc += res
			seen[res] = empty{}
		}

	}
	return acc, nil

}

type Frame struct {
	curr int
	idx  int
}

func part2Aux2(buttons []Button, upto int) map[int]empty {
	seen := map[int]empty{}
	var s stack.Stack[Frame]
	s.Push(Frame{curr: 0, idx: 0})
	for s.Len() > 0 {
		// the frame we just entered is valid
		currFrame, ok := s.PeekPtr()
		if !ok {
			break
		}
		if currFrame.idx >= len(buttons) || currFrame.idx < 0 || currFrame.curr >= upto {
			s.Pop()
			continue
		}
		seen[currFrame.curr] = empty{}

		// computing the next frame
		button := buttons[currFrame.idx]
		currFrame.idx += 1
		nextVal := EvalStep(button, currFrame.curr)

		// verify the next frame
		if _, ok := seen[nextVal]; ok {
			continue
		}
		s.Push(Frame{curr: nextVal, idx: 0})
	}
	return seen
}

func part2(elements []string) (int, error) {
	buttons, err := parseButtons(elements)
	if err != nil {
		return 0, err
	}
	acc := 0
	for k := range part2Aux2(buttons, intLimit) {
		acc += k
	}
	return acc, nil
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "expected part1 or part2 subcommand with path to input file\n")
		os.Exit(1)
	}
	var part Part
	switch os.Args[1] {
	case "part1":
		part = Part1
	case "part2":
		part = Part2
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand %q\n", os.Args[1])
		os.Exit(1)
	}

	// input validation
	source := os.Args[2]
	if exists, err := aoc.FileExists(source); err != nil || !exists {
		fmt.Fprintf(os.Stderr, "Error: %s is not a file\n", source)
		os.Exit(1)
	}

	var ret int
	switch part {
	case Part1:
		// real input loading
		content, err := os.ReadFile(source)
		if err != nil {
			fmt.Fprintf(os.Stderr, "unable to load inputs, Error: %v\n", err)
			os.Exit(1)
		}
		cleaned := strings.TrimSpace(string(content))

		splitted := strings.Split(cleaned, " ")
		res, err := part1(splitted)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to eval %v; err was %v", cleaned, err)
			os.Exit(1)

		}
		fmt.Printf("%d\n", res)

	case Part2:
		// real input loading
		// real input loading
		content, err := os.ReadFile(source)
		if err != nil {
			fmt.Fprintf(os.Stderr, "unable to load inputs, Error: %v\n", err)
			os.Exit(1)
		}
		cleaned := strings.TrimSpace(string(content))

		splitted := strings.Split(cleaned, " ")
		res, err := part2(splitted)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to eval %v; err was %v", cleaned, err)
			os.Exit(1)

		}
		fmt.Printf("%d\n", res)

	default:
		fmt.Fprintf(os.Stderr, "Failed to parse command\n")
		os.Exit(1)
	}
	fmt.Printf("%v", ret)

}
