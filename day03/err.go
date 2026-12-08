// module that defines the errors that are used
package main

import "errors"

type ErrBadForest struct {
	reason string
}

func (e ErrBadForest) Error() string {
	return e.reason
}

var ErrBadSquareScope = errors.New("SquareScope invariant not met")
