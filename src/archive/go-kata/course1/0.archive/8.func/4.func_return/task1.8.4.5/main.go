package main

import (
    . "fmt"
    "math"
)

func main() {
    Println(CalculatePercentageChange(1, 1.53456))
}

func CalculatePercentageChange(initialValue, finalValue float64) float64 {
    fraction := (finalValue / initialValue) - 1
    return math.Round(fraction * 1e4) / 1e2
}