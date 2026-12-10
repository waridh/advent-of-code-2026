// Notes:
//   - an edge case that we should think about is if the instruction
//     would be cut off.
package main

import (
	"advent-of-code-2026/internal/aoc"
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Part1Op int

const (
	Match Part1Op = iota
	Failed
	Assign
)

// predicate that checks if the character on the pattern
func charMatch(patternChar, lineChar rune) Part1Op {
	if IsWildCard(lineChar) {
		return Match
	} else if IsWildCard(patternChar) {
		return Assign
	} else if patternChar == lineChar {
		return Match
	} else {
		return Failed
	}
}

// function that tests if the pattern is valid at the index on the line
// returns true when the index is out of range or when the values that
// lines up between the pattern and the line are matching
// Returns true if a pattern of this length would match.
func checkLength(line Line, size int) bool {
	if size < 1 {
		return false
	}
	if size >= line.Len() {
		return true
	}
	// we have a pattern; we shall interate and then mutate the pattern
	// greedily
	pattern := []rune(line[:size])
	for i := 0; i < line.Len(); i += size {
		for j := range size {
			idx := i + j
			if idx >= line.Len() {
				goto End
			}
			lChar := rune(line[idx])
			switch charMatch(pattern[j], lChar) {
			case Failed:
				return false
			case Assign:
				pattern[j] = lChar
			case Match:
			default:
			}

		}
	}
End:
	return true
}

// the implementation for part 1. Operates on a single line.
// Notes:
//   - The instruction is going to get cut off automatically.
//   - there is a wildcard value
func part1(raw string) (int, error) {
	line, err := NewLine(raw)
	if err != nil {
		return 0, err
	}
	for i := range line.Len() {
		if checkLength(line, i) {
			return i, nil
		}
	}
	return line.Len(), nil
}

type Part int

const (
	Part1 Part = iota
	Part2
)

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
		file, err := os.Open(source)
		if err != nil {
			fmt.Fprintf(os.Stderr, "unable to load inputs, Error: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		ret = 0
		for scanner.Scan() {
			curr, err := part1(scanner.Text())
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n\tLine: %s", err, scanner.Text())
				os.Exit(1)
			}
			ret += curr
		}
		if scanner.Err() != nil {
			fmt.Fprintf(os.Stderr, "Scanner Error: %v", scanner.Err())
			os.Exit(1)

		}
	case Part2:
		// real input loading
		file, err := os.Open(source)
		if err != nil {
			fmt.Fprintf(os.Stderr, "unable to load inputs, Error: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()

		var sb strings.Builder
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			sb.WriteString(line)
		}
		if scanner.Err() != nil {
			fmt.Fprintf(os.Stderr, "Scanner Error: %v", scanner.Err())
			os.Exit(1)

		}
		ret, err = part1(sb.String())
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "Failed to parse command")
		os.Exit(1)
	}
	fmt.Printf("%v", ret)

}
