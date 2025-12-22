package main

import (
	"fmt"
	"log/slog"

	"github.com/Cut1as/calculator/internal/calculate"
	"github.com/Cut1as/calculator/internal/split"
)

func main() {
	var (
		expression string
		isError    bool
	)

	fmt.Scanln(&expression)

	parts := split.Split(expression)
	if parts == nil {
		fmt.Println("Ошибка: недопустимый символ или пустое выражение")
		return
	}

	result, isError := calculate.Calculate(parts, isError)
	if isError {
		fmt.Println("Ошибка: неверное выражение")
		return
	}

	slog.Info("Результат:", slog.AnyValue(result))
}
