package main

import (
	"fmt"
	"strconv"
	"unicode"
)

func main() {
	fmt.Print("Введите выражение (без пробелов): ")

	var expression string
	fmt.Scanln(&expression)

	parts := splitExpression(expression)
	if parts == nil {
		fmt.Println("Ошибка: недопустимый символ или пустое выражение")
		return
	}

	result := calculate(parts)
	if isError {
		fmt.Println("Ошибка: неверное выражение")
		return
	}

	fmt.Println("Результат:", result)
}

// Разделение текста на части
func splitExpression(text string) []string {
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

// Вычисления
var cursor int
var exprParts []string
var isError bool

func calculate(parts []string) float64 {
	cursor = 0
	exprParts = parts
	isError = false

	value := calcPlusMinus()
	if cursor != len(exprParts) {
		isError = true
	}

	return value
}

// + и -
func calcPlusMinus() float64 {
	if cursor < len(exprParts) && (exprParts[cursor] == "+" || exprParts[cursor] == "-") {
		sign := exprParts[cursor]
		cursor++
		value := calcMulDiv()
		if sign == "-" {
			return -value
		}
		return value
	}

	value := calcMulDiv()

	for cursor < len(exprParts) {
		sign := exprParts[cursor]

		if sign == "+" {
			cursor++
			value += calcMulDiv()
		} else if sign == "-" {
			cursor++
			value -= calcMulDiv()
		} else {
			break
		}
	}

	return value
}

//* и /

func calcMulDiv() float64 {
	value := calcValue()

	for cursor < len(exprParts) {
		sign := exprParts[cursor]

		if sign == "*" {
			cursor++
			value *= calcValue()
		} else if sign == "/" {
			cursor++
			next := calcValue()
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

//Обработка скобок

func calcValue() float64 {
	if cursor >= len(exprParts) {
		isError = true
		return 0
	}

	part := exprParts[cursor]

	if part == "(" {
		cursor++
		value := calcPlusMinus()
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
