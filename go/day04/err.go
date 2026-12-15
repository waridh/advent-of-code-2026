package main

import "fmt"

// invariant broken during line construction
type ErrBadLine struct {
	line string
}

func (e ErrBadLine) Error() string {
	return fmt.Sprintf("bad line: %s", e.line)
}
