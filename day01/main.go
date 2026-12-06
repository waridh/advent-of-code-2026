// The solution for day one advent of code
//
// I would like to represent the input value from AOC as a slice of integers. For this, we need a parsing function.
package main

import (
	"bufio"
	"cmp"
	"flag"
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

func main() {
	flag.Parse()
	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "Error: missing path to input")
		flag.Usage()
		os.Exit(1)
	}

	// input validation
	source := flag.Arg(0)
	if exists, err := fileExists(source); err != nil || !exists {
		fmt.Fprintf(os.Stderr, "Error: %s is not a file", source)
		flag.Usage()
		os.Exit(1)
	}

	// real input loading
	inputs, err := loadInput(source)
	if err != nil {
		log.Fatalf("unable to load inputs, Error: %v", err)
		os.Exit(1)
	}

	counter := make(map[int]int)
	for _, ele := range inputs {
		counter[ele]++
	}
	if len(counter) < topAmount {
		log.Fatalf("there is not %d distinct value in the input", topAmount)
		os.Exit(1)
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
	slices.Reverse(counterAList)
	topValues := [topAmount]int{}
	for i := range topAmount {
		topValues[i] = counterAList[i][0]
	}
	acc := 1
	for _, v := range topValues {
		acc *= v
	}
	fmt.Printf("%v\n", acc)
}
