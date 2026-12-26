/* this is for converting the input value to the domain types
 */

package main

import (
	"fmt"
	"regexp"
)

type parseRule struct {
	re    *regexp.Regexp
	build func(groups []string) (Expr, error)
}

var rules = []parseRule{
	{ // at expression
		re: regexp.MustCompilePOSIX(`^([A-Z]*) is at (\d*),(\d*)`),
		build: func(groups []string) (Expr, error) {
			return nil, nil
		},
	},
	{ // relative expression
		re: regexp.MustCompilePOSIX(`^([A-Za-z]*) is ([+-]?\d*),([+-]?\d*) from ([A-Za-z]*)`),
		build: func(groups []string) (Expr, error) {
			return nil, nil
		},
	},
	{ // between expression
		re: regexp.MustCompilePOSIX(`^([A-Za-z]*) is between ([a-zA-Z]*) and ([a-zA-Z]*)`),
		build: func(groups []string) (Expr, error) {
			return nil, nil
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
