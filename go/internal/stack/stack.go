/* This package provides the representation of a stack
 */
package stack

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop method that returns true when an item was successfully popped.
func (s *Stack[T]) Pop() bool {
	if len(s.items) == 0 {
		return false
	}
	var zero T
	idx := len(s.items) - 1
	s.items[idx] = zero
	s.items = s.items[:idx]
	return true
}

func (s Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}
func (s Stack[T]) PeekPtr() (*T, bool) {
	if len(s.items) == 0 {
		return nil, false
	}
	return &s.items[len(s.items)-1], true
}

func (s Stack[T]) Len() int {
	return len(s.items)
}
