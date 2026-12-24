package main

import (
	"strconv"
	"strings"
)

func applyAppend(amount, in int) (int, error) {
	appendVal := strconv.Itoa(amount)
	currVal := strconv.Itoa(in)
	res := currVal + appendVal
	return strconv.Atoi(res)
}

func applyMult(amount, in int) (int, error) {
	return in * amount, nil
}
func applyDiv(amount, in int) (int, error) {
	return in / amount, nil
}

func applyConvert(from, to, in int) (int, error) {
	// very simple algorithm, scan and build a new string
	inStr := strconv.Itoa(in)
	fromChar := rune('0' + from)
	toChar := rune('0' + to)
	var sb strings.Builder
	for _, c := range inStr {
		if c == fromChar {
			sb.WriteRune(toChar)
		} else {
			sb.WriteRune(c)
		}
	}
	return strconv.Atoi(sb.String())
}

func applyOct(in int) (int, error) {
	asOct := strconv.FormatInt(int64(in), 8)
	return strconv.Atoi(asOct)
}
func applyBksp(in int) (int, error) {
	currVal := strconv.Itoa(in)
	if len(currVal) < 2 {
		return 0, nil
	} else {
		return strconv.Atoi(currVal[:len(currVal)-1])
	}
}

const intLimit = 10000

func EvalStep(button Button, initial int) int {
	newVal := 0
	var err error = nil
	switch v := button.(type) {
	case Append:
		newVal, err = applyAppend(v.value, initial)
	case Mult:
		newVal, err = applyMult(v.value, initial)
	case Div:
		newVal, err = applyDiv(v.value, initial)
	case Convert:
		newVal, err = applyConvert(v.from, v.to, initial)
	case Oct:
		newVal, err = applyOct(initial)
	case Bksp:
		newVal, err = applyBksp(initial)
	}
	if err != nil {
		return initial
	}
	if newVal >= intLimit {
		return initial
	}
	return newVal
}

func Eval(cmds []Button, initial int) int {
	acc := initial
	for _, cmd := range cmds {
		ret := EvalStep(cmd, acc)
		acc = ret
	}
	return acc
}
