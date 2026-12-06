// this module contains the top level tests for day one
package main

import "testing"

var testInput = []int{
	57,
	57,
	55,
	57,
	76,
	78,
	57,
	45,
	43,
	78,
	43,
	76,
	43,
	78,
	57,
	45,
	57,
	76,
	43,
	43,
	76,
}

const expectedPart1 = 186276
const expectedPart2 = 193050

func TestPart1(t *testing.T) {
	res, err := part1(testInput)
	if err != nil {
		t.Errorf("part1 invocation failed\n")
	}
	if res != expectedPart1 {
		t.Errorf("expected %d, found %d", expectedPart1, res)
	}
}
func TestPart2(t *testing.T) {
	res, err := part2(testInput)
	if err != nil {
		t.Errorf("part2 invocation failed\n")
	}
	if res != expectedPart2 {
		t.Errorf("expected %d, found %d", expectedPart1, res)
	}

}
