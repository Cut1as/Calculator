package calculate

import "github.com/Cut1as/calculator/internal/math"

func Calculate(parts []string, isError bool) (float64, bool) {
	var (
		cursor int
	)

	cursor = 0
	isError = false

	value := math.CalcPlusMinus(cursor, parts, isError)
	if cursor != len(parts) {
		isError = true
	}

	return value, isError
}
