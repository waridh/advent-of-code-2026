package stack

import "testing"

func assertHasPeek[S comparable](t *testing.T, s *Stack[S], expected S) {
	t.Helper()
	val, ok := s.Peek()
	if !ok {
		t.Error("Stack is empty")
	}
	if val != expected {
		t.Errorf("Stack(%v) top is %v; want %v", s, val, expected)
	}
}
func assertNoPeek[S comparable](t *testing.T, s *Stack[S]) {
	t.Helper()
	_, ok := s.Peek()
	if ok {
		t.Errorf("Stack is not empty; found Stack%v", s)
	}
}

func assertStackLen[T any](t *testing.T, s *Stack[T], expected int) {
	t.Helper()
	if s.Len() != expected {
		t.Errorf("Stack%v.Len() = %v; want %v", s, s.Len(), expected)
	}

}

func TestEquality(t *testing.T) {
	var dut Stack[int]
	dut.Push(7)
	dut.Push(11)
	assertHasPeek(t, &dut, 11)
	assertStackLen(t, &dut, 2)
	if !dut.Pop() {
		t.Errorf("failed to pop Stack%v", dut)
	}
	assertHasPeek(t, &dut, 7)
	assertStackLen(t, &dut, 1)
	val, ok := dut.PeekPtr()
	if !ok {
		t.Error("failed to get pointer")
	}
	*val = 79
	assertHasPeek(t, &dut, 79)
	if !dut.Pop() {
		t.Errorf("failed to pop Stack%v", dut)
	}
	assertStackLen(t, &dut, 0)
	assertNoPeek(t, &dut)
}
