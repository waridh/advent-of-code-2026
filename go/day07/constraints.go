/* file that provides the evaluator
 */

package main

import "maps"

type Constraints struct {
	graphs map[ID]Expr
}

func NewConstraints() Constraints {
	return NewConstraintsFromMapping(make(map[ID]Expr))
}
func NewConstraintsFromMapping(m map[ID]Expr) Constraints {
	return Constraints{
		graphs: m,
	}
}

func (c *Constraints) Add(id ID, expr Expr) error {
	if id != expr.ID() {
		return ErrIDMismatch{}
	}
	c.graphs[id] = expr
	return nil
}

func (c *Constraints) Equal(other Constraints) bool {
	return maps.Equal(c.graphs, other.graphs)
}

func (c *Constraints) Get(id ID) (Expr, bool) {
	v, ok := c.graphs[id]
	return v, ok
}

func intAverage(a, b int) int {
	return (a + b) / 2
}

// function that will evaluate the coordinate of the target.
func (c *Constraints) Eval(target ID) ([2]int, error) {
	value, ok := c.graphs[target]
	if !ok {
		var zero [2]int
		return zero, ErrTargetNotFound{ID: target, Context: "constraints"}
	}
	switch v := value.(type) {
	case At:
		return [2]int{v.X, v.Y}, nil
	case From:
		other, err := c.Eval(v.Ref)
		if err != nil {
			return other, err
		}
		return [2]int{v.X + other[0], v.Y + other[1]}, nil
	case Between:
		first, err := c.Eval(v.Pair[0])
		if err != nil {
			return first, err
		}
		second, err := c.Eval(v.Pair[1])
		if err != nil {
			return second, err
		}
		return [2]int{
			intAverage(first[0], second[0]),
			intAverage(first[1], second[1]),
		}, nil
	default:
		var zero [2]int
		return zero, ErrTargetNotFound{ID: target, Context: "constraints"}
	}
}
