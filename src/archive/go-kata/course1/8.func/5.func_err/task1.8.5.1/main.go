package main

import (
//    "errors"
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
    if initialValueFloat64 == 0 && finalValueFloat64 == 0 {
        return 0, nil
    }
    if initialValueFloat64 == 0 {
        return 0, nil //errors.New(initialValue+" "+finalValue)
    }
    return ((finalValueFloat64 / initialValueFloat64) - 1) * 100, nil
}