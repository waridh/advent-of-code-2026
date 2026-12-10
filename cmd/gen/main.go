// Gen is a helper script that generates the boilerplate for a new
// advent of code day program.
//
// Usage:
//
//	go run ./cmd/gen <day>
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

var ErrIsDir = errors.New("path is a directory")

// function that writes `content` to `path` if the file pointed to by
// path does not already exist. Side effect for this function is that it writes to a file.
func writeIfMissing(path, content string) error {
	info, err := os.Stat(path)
	// invariant broken while the API does not see an error
	if err == nil && info.IsDir() {
		// seeing a directory should raise an error
		return ErrIsDir
	} else if err == nil {
		// no failure, and it is legal invariant
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		// catch all error case that we don't accept
		return err
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0755)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := file.WriteString(content); err != nil {
		return err
	}

	return nil
}

func main() {
	// 1. validate parameters
	// 2. parse the value
	// 3. resolve the path
	// 4. find if the required files are there
	// 5. write if those files are not there

	// validate parameters
	if len(os.Args) < 2 {
		fmt.Println("Error: Day parameter not found")
		fmt.Println("Usage: go run ./cmd/gen <day>")
		os.Exit(1)
	}

	// parse the input value
	day, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("Error: Could not parse day")
		fmt.Println("Usage: go run ./cmd/gen <day>")
		os.Exit(1)
	}

	// building the path name from input
	relDir := fmt.Sprintf("day%02d", day)

	err = os.MkdirAll(relDir, 0755)
	if err != nil {
		fmt.Println("Error: Could not write directory")
		fmt.Println("Usage: go run ./cmd/gen <day>")
		os.Exit(1)
	}

	mainPath := filepath.Join(relDir, "main.go")
	testPath := filepath.Join(relDir, "main_test.go")
	if err := writeIfMissing(mainPath, `package main
func part1() {}
func main() {}`); err != nil {
		_ = fmt.Errorf("%v\n", err)
		os.Exit(1)
	}
	if err := writeIfMissing(testPath, `package main
import "testing"
func TestPart1(t *testing.T) {
    tests := []struct {
		name     string
		input    string
		expected int
	}{}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
		})
	}    
}`); err != nil {
		_ = fmt.Errorf("%v\n", err)
		os.Exit(1)
	}

}
