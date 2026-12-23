package main

// the current strategy for this segment.
// - write funcs that transforms a value based on the command
// - write a composer
// - write the part1 program that uses the composer with an init
//   value of 0
// - I made the mistake of making the command type, since we just
//   need the expression.

// func exprNilGuard(v Expression, expected string) error {
// 	if v == nil {
// 		return ErrExpressionNil{Type: expected}
// 	}
// 	return nil
// }

// func applyAppend(amount, in int) (int, error) {
// 	appendVal := strconv.Itoa(amount)
// 	currVal := strconv.Itoa(in)
// 	res := currVal + appendVal
// 	return strconv.Atoi(res)
// }
// func applyMult(amount, in int) (int, error) {
// 	return in * amount, nil
// }
// func applyDiv(amount, in int) (int, error) {
// 	return in / amount, nil
// }

// func applyReplace(from, to, in int) (int, error) {
// 	// very simple algorithm, scan and build a new string
// 	inStr := strconv.Itoa(in)
// 	fromChar := rune('0' + from)
// 	toChar := rune('0' + to)
// 	var sb strings.Builder
// 	for _, c := range inStr {
// 		if c == fromChar {
// 			sb.WriteRune(toChar)
// 		} else {
// 			sb.WriteRune(c)
// 		}
// 	}
// 	return strconv.Atoi(sb.String())
// }

// func applyOct(in int) (int, error) {
// 	asOct := strconv.FormatInt(int64(in), 8)
// 	return strconv.Atoi(asOct)
// }
// func applyBksp(in int) (int, error) {
// 	currVal := strconv.Itoa(in)
// 	if len(currVal) < 2 {
// 		return 0, nil
// 	} else {
// 		return strconv.Atoi(currVal[:len(currVal)-1])
// 	}
// }

// func evalIdentifier(ident string, in int) (int, error) {
// 	switch ident {
// 	case "bksp":
// 		return applyBksp(in)
// 	case "oct":
// 		return applyOct(in)
// 	default:
// 		return in, ErrEvalFail{Msg: fmt.Sprintf("unknown ident: %v", ident)}
// 	}

// }
// func evalPrefix(op Prefix, in int) (int, error) {
// 	switch op.Operator {
// 	case "*":
// 		operand, err := evalExpr(op.Operand, 0)
// 		if err != nil {
// 			return in, err
// 		}
// 		return applyMult(operand, in)
// 	case "/":
// 		operand, err := evalExpr(op.Operand, 0)
// 		if err != nil {
// 			return in, err
// 		}
// 		return applyDiv(operand, in)
// 	default:
// 		return in, ErrEvalFail{Msg: fmt.Sprintf("unknown prefix operator: %v", op)}
// 	}
// }
// func evalInfix(op Infix, in int) (int, error) {
// 	switch op.Operator {
// 	case "->":
// 		left, err := evalExpr(op.Left, 0)
// 		if err != nil {
// 			return in, err
// 		}
// 		right, err := evalExpr(op.Right, 0)
// 		if err != nil {
// 			return in, err
// 		}
// 		return applyReplace(left, right, in)
// 	default:
// 		return in, ErrEvalFail{Msg: fmt.Sprintf("unknown prefix operator: %v", op)}
// 	}
// }
// func evalExpr(expr Expression, in int) (int, error) {
// 	var ret int
// 	var err error
// 	switch v := expr.(type) {
// 	case *IntLiteral:
// 		ret, err = applyAppend(v.Value, in)
// 	case *Identifier:
// 		ret, err = evalIdentifier(v.Identifier, in)
// 	case *Prefix:
// 		ret, err = evalPrefix(*v, in)
// 	case *Infix:
// 		ret, err = evalInfix(*v, in)
// 	}
// 	if err != nil {
// 		return ret, err
// 	}
// 	return ret, nil
// }

// func evalCmd(cmd Command, in int) (int, error) {
// 	err := exprNilGuard(cmd.Expression, "Expression")
// 	if err != nil {
// 		return in, err
// 	}
// 	return evalExpr(cmd.Expression, in)
// }

// func Eval(cmds []Command, initial int) (int, error) {
// 	acc := initial
// 	for _, cmd := range cmds {
// 		ret, err := evalCmd(cmd, acc)
// 		if err != nil {
// 			return 0, err
// 		}
// 		acc = ret
// 	}
// 	return acc, nil
// }
