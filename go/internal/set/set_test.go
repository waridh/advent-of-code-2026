package set

import (
	"testing"
)

func assertLen[T comparable](t *testing.T, s Set[T], expected int) bool {
	res := s.Len()
	if res != expected {
		t.Errorf("s.Len() = %v; want %v", res, expected)
		return false
	}
	return true
}
func assertContainsAux[T comparable](t *testing.T, s Set[T], lookup T, expected bool) bool {
	res := s.Contains(lookup)
	if res != expected {
		t.Errorf("s.Contains(%v) = %v; want %v", lookup, res, expected)
		return false
	}
	return true
}
func assertContains[T comparable](t *testing.T, s Set[T], lookup T) bool {
	return assertContainsAux(t, s, lookup, true)
}
func assertNotContains[T comparable](t *testing.T, s Set[T], lookup T) bool {
	return assertContainsAux(t, s, lookup, false)
}

func TestSetBasic(t *testing.T) {
	s := New[int]()
	assertLen(t, s, 0)
	s.Insert(7)
	assertContains(t, s, 7)
	s.Insert(67)
	s.Insert(99)
	assertContains(t, s, 67)
	assertContains(t, s, 99)
	assertContains(t, s, 7)
	assertLen(t, s, 3)
	s.Delete(67)
	assertLen(t, s, 2)
	assertNotContains(t, s, 67)
	assertContains(t, s, 99)
	assertContains(t, s, 7)
	s.Clear()
	assertLen(t, s, 0)
	assertNotContains(t, s, 67)
	assertNotContains(t, s, 99)
	assertNotContains(t, s, 7)
}
