package main

import (
    "errors"
    "strconv"
)

func main() {}

func CalculatePercentageChange(initialValue, finalValue string) (float64, error) {
    initialValueFloat64, err := strconv.ParseFloat(initialValue, 64)
    if err != nil {
        return 0, err
    }
    finalValueFloat64, err := strconv.ParseFloat(finalValue, 64)
    if err != nil {
        return 0, err
    }
    if initialValueFloat64 < 1e-4 {
        return 0, errors.New("Division by zero")
    }
    return ((finalValueFloat64 / initialValueFloat64) - 1) * 100, nil
}