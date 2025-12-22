package split

import "unicode"

func Split(text string) []string {
	var parts []string
	var currentNumber string

	for _, symbol := range text {
		if unicode.IsDigit(symbol) || symbol == '.' {
			currentNumber += string(symbol)
		} else {
			if currentNumber != "" {
				parts = append(parts, currentNumber)
				currentNumber = ""
			}

			if symbol == '+' || symbol == '-' || symbol == '*' ||
				symbol == '/' || symbol == '(' || symbol == ')' {
				parts = append(parts, string(symbol))
			} else {
				return nil
			}
		}
	}

	if currentNumber != "" {
		parts = append(parts, currentNumber)
	}

	if len(parts) == 0 {
		return nil
	}

	return parts
}
