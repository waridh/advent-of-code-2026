/* This package provides the abstraction for sets.
 */
package set

import (
	"fmt"
	"iter"
	"maps"
	"strings"
)

type Set[T comparable] struct {
	items map[T]struct{}
}

func New[T comparable](items ...T) Set[T] {
	s := Set[T]{
		items: make(map[T]struct{}, len(items)),
	}
	for _, v := range items {
		s.Insert(v)
	}
	return s
}

func (s Set[T]) String() string {
	var sb strings.Builder
	sb.WriteString("set{")
	i := 0
	for v := range s.All() {
		if i > 0 {
			sb.WriteString(", ")
		}
		fmt.Fprintf(&sb, "%v", v)
		i++
	}
	sb.WriteByte('}')
	return sb.String()
}

func (s *Set[T]) Len() int {
	return len(s.items)
}

func (s *Set[T]) Clear() {
	clear(s.items)
}

func (s *Set[T]) All() iter.Seq[T] {
	return maps.Keys(s.items)
}

func (s *Set[T]) Insert(value T) {
	if s.items == nil {
		s.items = make(map[T]struct{})
	}
	s.items[value] = struct{}{}
}

func (s *Set[T]) Contains(value T) bool {
	_, ok := s.items[value]
	return ok
}

func (s *Set[T]) Delete(value T) {
	delete(s.items, value)
}
