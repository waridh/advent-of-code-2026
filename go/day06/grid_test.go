package main

import (
	"fmt"
	"testing"
)

func assertFindCoord(t *testing.T, grid Grid, input int, expected [2]int) {
	t.Helper()
	loc, ok := grid.FindCoord(input)
	msg := fmt.Sprintf("grid.FindCoord(%v) = %v, %v; want %v, true", input, loc, ok, expected)
	if !ok || loc[0] != 0 && loc[1] != 1 {
		t.Errorf("%v", msg)
	}

}

func TestFindCoord(t *testing.T) {
	g := [][]int{
		{4, 9, 2},
		{1, 6, 5},
		{3, 8, 7},
	}
	grid := NewFromSlice(g)
	assertFindCoord(t, grid, 4, [2]int{0, 0})
	assertFindCoord(t, grid, 6, [2]int{1, 1})
	assertFindCoord(t, grid, 2, [2]int{0, 2})
	v, ok := grid.FindCoord(77)
	if ok {
		msg := fmt.Sprintf("grid.FindCoord(%v) = %v, %v; want _, false", 77, v, ok)
		t.Error(msg)
	}
}

func assertGridEqual(t *testing.T, grid Grid, expected [][]int) bool {
	e := NewFromSlice(expected)
	if !grid.Equal(e) {
		t.Errorf("not equal:\n%+v\n\n%+v\n", grid, e)
		return false
	}
	return true

}

func TestClockwise(t *testing.T) {
	tests := [...]struct {
		name           string
		initial        [][]int
		expectedStates [][][]int
	}{
		{
			name: "3x3",
			initial: [][]int{
				{4, 9, 2},
				{1, 6, 5},
				{3, 8, 7},
			},
			expectedStates: [][][]int{
				{
					{3, 1, 4},
					{8, 6, 9},
					{7, 5, 2},
				},
				{
					{7, 8, 3},
					{5, 6, 1},
					{2, 9, 4},
				},
				{
					{2, 5, 7},
					{9, 6, 8},
					{4, 1, 3},
				},
				{
					{4, 9, 2},
					{1, 6, 5},
					{3, 8, 7},
				},
			},
		}, {
			name: "4x4",
			initial: [][]int{
				{1, 2, 3, 4},
				{5, 6, 7, 8},
				{9, 10, 11, 12},
				{13, 14, 15, 16},
			},
			expectedStates: [][][]int{
				{
					{13, 9, 5, 1},
					{14, 10, 6, 2},
					{15, 11, 7, 3},
					{16, 12, 8, 4},
				},
				{
					{16, 15, 14, 13},
					{12, 11, 10, 9},
					{8, 7, 6, 5},
					{4, 3, 2, 1},
				},
				{
					{4, 8, 12, 16},
					{3, 7, 11, 15},
					{2, 6, 10, 14},
					{1, 5, 9, 13},
				},
				{
					{1, 2, 3, 4},
					{5, 6, 7, 8},
					{9, 10, 11, 12},
					{13, 14, 15, 16},
				},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			init := NewFromSlice(tc.initial)
			for _, expected := range tc.expectedStates {
				init.Clockwise()
				assertGridEqual(t, init, expected)
			}
		})
	}
}
func TestReflect(t *testing.T) {
	tests := [...]struct {
		name           string
		initial        [][]int
		expectedStates [][]int
	}{
		{
			name: "3x3",
			initial: [][]int{
				{4, 9, 2},
				{1, 6, 5},
				{3, 8, 7},
			},
			expectedStates: [][]int{
				{2, 9, 4},
				{5, 6, 1},
				{7, 8, 3},
			},
		}, {
			name: "4x4",
			initial: [][]int{
				{1, 2, 3, 4},
				{5, 6, 7, 8},
				{9, 10, 11, 12},
				{13, 14, 15, 16},
			},
			expectedStates: [][]int{

				{4, 3, 2, 1},
				{8, 7, 6, 5},
				{12, 11, 10, 9},
				{16, 15, 14, 13},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			init := NewFromSlice(tc.initial)
			init.Reflect()
			assertGridEqual(t, init, tc.expectedStates)

		})
	}
}
