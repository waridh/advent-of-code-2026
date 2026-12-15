package main

import (
	"errors"
	"slices"
)

// `TrackCursor` acts as the repeating course
// Representational Invariant:
//   - The index is where the thing has moved
type TrackCursor struct {
	pattern TrackPattern
	index   int
}

func NewTrackCursor(pattern TrackPattern) TrackCursor {
	return TrackCursor{pattern: pattern, index: 0}
}

func (cursor TrackCursor) Len() int {
	return len(cursor.pattern)
}

func (cursor TrackCursor) PatternPosition() int {
	return cursor.index % cursor.Len()
}

func (cursor TrackCursor) CurrentColor() Color {
	return cursor.pattern[cursor.PatternPosition()]
}

func (cursor *TrackCursor) Move(value int) {
	cursor.index += value
}

func (cursor TrackCursor) Pattern() TrackPattern {
	return slices.Clone(cursor.pattern)
}

func (cursor TrackCursor) Distance() int {
	return cursor.index
}

// Returns the rest of the pattern, not including the color
// that the index is currently on.
func (cursor TrackCursor) Front() TrackPattern {
	cloned := slices.Clone(cursor.pattern)
	p := cursor.PatternPosition()
	return slices.Concat(cloned[p+1:], cloned[:p+1])
}

// Returns:
//
// (distance, seen) where `seen` is true when it is in the
// pattern and `distance` is the index distance until that
// color.
func (cursor TrackCursor) NextSeen(c Color) (int, bool) {
	for i, v := range cursor.Front() {
		if v == c {
			return i + 1, true
		}
	}
	return -1, false
}

var ErrColorNotFound = errors.New("Target color not found")

func (cursor *TrackCursor) MoveNext(c Color) error {
	distance, found := cursor.NextSeen(c)
	if !found {
		return ErrColorNotFound
	}
	cursor.Move(distance)
	return nil

}
