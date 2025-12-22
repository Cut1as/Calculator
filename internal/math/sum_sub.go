package math

import "github.com/Cut1as/calculator/internal/multi"

func CalcPlusMinus(cursor int, exprParts []string, isError bool) float64 {
	if cursor < len(exprParts) && (exprParts[cursor] == "+" || exprParts[cursor] == "-") {
		sign := exprParts[cursor]
		cursor++
		value := multi.CalcMulDiv(cursor, exprParts, isError)
		if sign == "-" {
			return -value
		}
		return value
	}

	value := multi.CalcMulDiv(cursor, exprParts, isError)

	for cursor < len(exprParts) {
		sign := exprParts[cursor]

		if sign == "+" {
			cursor++
			value += multi.CalcMulDiv(cursor, exprParts, isError)
		} else if sign == "-" {
			cursor++
			value -= multi.CalcMulDiv(cursor, exprParts, isError)
		} else {
			break
		}
	}

	return value
}
