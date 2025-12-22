package value

import (
	"strconv"

	"github.com/Cut1as/calculator/internal/math"
)

func CalcValue(cursor int, exprParts []string, isError bool) float64 {
	if cursor >= len(exprParts) {
		isError = true
		return 0
	}

	part := exprParts[cursor]

	if part == "(" {
		cursor++
		value := math.CalcPlusMinus(cursor, exprParts, isError)
		if cursor >= len(exprParts) || exprParts[cursor] != ")" {
			isError = true
			return 0
		}
		cursor++
		return value
	}

	cursor++
	number, err := strconv.ParseFloat(part, 64)
	if err != nil {
		isError = true
		return 0
	}

	return number
}
