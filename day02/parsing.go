package main

import "errors"

var ErrUnknownColor = errors.New("unrecognized color")

var charToColorMap = map[rune]Color{
	'r': Red,
	'o': Orange,
	'y': Yellow,
	'g': Green,
	'b': Blue,
	'v': Violet,
}

func colorOfChar(c rune) (Color, error) {
	if val, ok := charToColorMap[c]; ok {
		return val, nil
	} else {
		return Red, ErrUnknownColor
	}
}

func parseProgram(raw string) ([]Color, error) {
	ret := []Color{}
	for _, c := range raw {
		color, err := colorOfChar(c)
		if err != nil {
			return nil, err
		}
		ret = append(ret, color)
	}
	return ret, nil
}
