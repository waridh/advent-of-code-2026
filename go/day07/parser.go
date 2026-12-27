/* this is for converting the input value to the domain types
 */

package main

import (
	"fmt"
	"iter"
	"regexp"
	"strconv"
	"strings"
)

type parseRule struct {
	re    *regexp.Regexp
	build func(groups []string) (Expr, error)
}

var rules = []parseRule{
	{ // at expression
		re: regexp.MustCompile(`^([A-Z]*) is at (\d*),(\d*)`),
		build: func(groups []string) (Expr, error) {
			if len(groups) != 4 {
				return nil, ErrParseIssue{Msg: fmt.Sprintf("failed to capture groups: %v", groups)}
			}

			id := groups[1]
			x, err := strconv.Atoi(groups[2])
			if err != nil {
				return nil, err
			}
			y, err := strconv.Atoi(groups[3])
			if err != nil {
				return nil, err
			}

			return At{id: ID(id), X: x, Y: y}, nil
		},
	},
	{ // relative expression
		re: regexp.MustCompile(`^([A-Za-z]*) is ([+-]?\d*),([+-]?\d*) from ([A-Za-z]*)`),
		build: func(groups []string) (Expr, error) {
			if len(groups) != 5 {
				return nil, ErrParseIssue{Msg: fmt.Sprintf("failed to capture groups: %v", groups)}
			}
			id := ID(groups[1])
			x, err := strconv.Atoi(groups[2])
			if err != nil {
				return nil, err
			}
			y, err := strconv.Atoi(groups[3])
			if err != nil {
				return nil, err
			}
			ref := ID(groups[4])
			return From{
				id:  id,
				X:   x,
				Y:   y,
				Ref: ref,
			}, nil
		},
	},
	{ // between expression
		re: regexp.MustCompile(`^([A-Za-z]*) is between ([a-zA-Z]*) and ([a-zA-Z]*)`),
		build: func(groups []string) (Expr, error) {
			if len(groups) != 4 {
				return nil, ErrParseIssue{Msg: fmt.Sprintf("failed to capture groups: %v", groups)}
			}
			id := ID(groups[1])
			first := ID(groups[2])
			second := ID(groups[3])
			return Between{id: id, Pair: [2]ID{first, second}}, nil
		},
	},
}

func ParseLine(line string) (Expr, error) {
	for _, r := range rules {
		if m := r.re.FindStringSubmatch(line); m != nil {
			return r.build(m)
		}
	}
	return nil, ErrParseIssue{Msg: fmt.Sprintf("failed to match: %v", line)}
}

func ParseLines(lines iter.Seq2[string, error]) (Constraints, error) {
	ret := NewConstraints()
	for s, err := range lines {
		if err != nil {
			var zero Constraints
			return zero, err
		}
		cleaned := strings.TrimSpace(s)
		if len(cleaned) == 0 {
			continue
		}
		parsed, err := ParseLine(cleaned)
		if err != nil {
			var zero Constraints
			return zero, err
		}
		ret.Add(parsed.ID(), parsed)
	}
	return ret, nil
}
