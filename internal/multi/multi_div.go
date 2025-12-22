package multi

import (
	val "github.com/Cut1as/calculator/internal/value"
)

func CalcMulDiv(cursor int, exprParts []string, isError bool) float64 {
	value := val.CalcValue(cursor, exprParts, isError)

	for cursor < len(exprParts) {
		sign := exprParts[cursor]

		if sign == "*" {
			cursor++
			value *= val.CalcValue(cursor, exprParts, isError)
		} else if sign == "/" {
			cursor++
			next := val.CalcValue(cursor, exprParts, isError)
			if next == 0 {
				isError = true
				return 0
			}
			value /= next
		} else {
			break
		}
	}

	return value
}
