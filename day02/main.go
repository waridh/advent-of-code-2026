// NOTES:
// there are 6 variants
// We are writing a sort of small interpreter.
// there is a program and a track.
// The track is a repeating series of variants
// The program does not look at the current square that it is on
package main

type Color int

// faux enum type
const (
	Red Color = iota
	Orange
	Yellow
	Green
	Blue
	Violet
)

type TrackPattern []Color
type TrackProgram []Color

var part1TrackPattern TrackPattern = []Color{
	Red,
	Orange,
	Yellow,
	Green,
	Blue,
	Violet,
}

func part1(program TrackProgram) int {
	return 0
}

func main() {

}
