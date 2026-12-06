// The solution for day one advent of code
//
// I would like to represent the input value from AOC as a slice of integers. For this, we need a parsing function.
package main

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func fileExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return !info.IsDir(), nil

}

var ErrNotEnoughVariants = errors.New("not enough distinct values")

func aocDay1(inputs []int, ascending bool) (int, error) {
	counter := make(map[int]int)
	for _, ele := range inputs {
		counter[ele]++
	}
	if len(counter) < topAmount {
		log.Fatalf("there is not %d distinct value in the input", topAmount)
		return -1, ErrNotEnoughVariants
	}
	counterAList := [][2]int{}
	for key, value := range counter {
		counterAList = append(counterAList, [2]int{key, value})
	}
	// Invariant: There is enough elements for the output
	slices.SortFunc(counterAList, func(a, b [2]int) int {
		if c := cmp.Compare(a[1], b[1]); c != 0 {
			return c
		}
		return cmp.Compare(a[0], b[0])
	})
	if !ascending {
		slices.Reverse(counterAList)
	}
	topValues := [topAmount]int{}
	for i := range topAmount {
		topValues[i] = counterAList[i][0]
	}
	acc := 1
	for _, v := range topValues {
		acc *= v
	}
	return acc, nil
}

func part1(inputs []int) (int, error) {
	return aocDay1(inputs, false)
}
func part2(inputs []int) (int, error) {
	return aocDay1(inputs, true)
}

// Function that loads the input file from the path. Returns a slice
// of integers from the value
// Preconditions:
//   - The path must exist
func loadInput(path string) ([]int, error) {
	file, err := os.OpenFile(path, os.O_RDONLY, 0644)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var inputs []int
	fileScanner := bufio.NewScanner(file)
	for fileScanner.Scan() {
		line := strings.TrimSpace(fileScanner.Text())
		if line == "" {
			continue // skip empty lines
		}

		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, num)
	}
	if err := fileScanner.Err(); err != nil {
		return nil, err
	}
	return inputs, nil
}

const topAmount = 3

type Part int

const (
	Part1 Part = iota
	Part2
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "expected part1 or part2 sub-command\n")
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
	if exists, err := fileExists(source); err != nil || !exists {
		fmt.Fprintf(os.Stderr, "Error: %s is not a file", source)
		os.Exit(1)
	}

	// real input loading
	inputs, err := loadInput(source)
	if err != nil {
		log.Fatalf("unable to load inputs, Error: %v", err)
		os.Exit(1)
	}
	var acc int
	switch part {
	case Part1:
		acc, err = part1(inputs)
	case Part2:
		acc, err = part2(inputs)
	default:
		fmt.Fprintf(os.Stderr, "hit never branch\n")
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("%v\n", acc)
}
