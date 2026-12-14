// day 5 has to do with writing an interpreter; a small one without
// conditionals.
package main

import (
	"advent-of-code-2026/internal/aoc"
	"fmt"
	"iter"
	"maps"
	"os"
	"slices"
	"strings"
)

func part1Eval(s string) (int, error) {
	l := NewLexer(s)
	p := NewParser(&l)
	cmds, err := p.ParseCommands()
	if err != nil {
		return 0, err
	}
	return Eval(cmds, 0)
}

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

func part1ArenaOfElements(elements []string) iter.Seq[[]string] {
	var ret []iter.Seq[[]string]
	// we are getting the permutation
	var pool [][]string
	for range 3 {
		pool = append(pool, elements)
		// outer loop goes over the choose size
		ret = append(ret, product(pool...))
	}
	return seqConcat(ret...)
}

func part1ArenaToInput(p1a iter.Seq[[]string]) []string {
	type empty struct{}
	out := make(map[string]empty)
	for v := range p1a {
		out[strings.Join(v, "")] = empty{}
	}
	return slices.Sorted(maps.Keys(out))
}

func part1MakePrograms(elements []string) []string {
	return part1ArenaToInput(part1ArenaOfElements(elements))
}
func part2ArenaOfElements(elements []string) iter.Seq[[]string] {
	var ret []iter.Seq[[]string]
	// we are getting the permutation
	var pool [][]string
	for range len(elements) + 3 {
		pool = append(pool, elements)
		// outer loop goes over the choose size
		ret = append(ret, product(pool...))
	}
	return seqConcat(ret...)
}

func part2MakePrograms(elements []string) []string {
	return part1ArenaToInput(part2ArenaOfElements(elements))
}

type empty struct{}

func part1(elements []string) (int, error) {
	arena := part1MakePrograms(elements)
	res := make(map[int]empty)
	for _, v := range arena {
		ret, err := part1Eval(v)
		if err != nil {
			return 0, err
		}
		res[ret] = empty{}
	}
	acc := 0
	for v := range res {
		acc += v
	}
	return acc, nil

}
func part2(elements []string) (int, error) {

	arena := part2MakePrograms(elements)
	res := make(map[int]empty)
	for _, v := range arena {
		ret, err := part1Eval(v)
		if err != nil {
			return 0, err
		}
		if ret < 10000 {
			res[ret] = empty{}
		}
	}
	acc := 0
	for v := range res {
		acc += v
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
		fmt.Fprintf(os.Stderr, "Error: %s is not a file", source)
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
