package main

import (
    "fmt"
    "math"
)

func main() {
    isEqual, diff := CompareRoundedValues(1.011, 1.022, 2)
    fmt.Println(isEqual, diff)
}

func CompareRoundedValues(a, b float64, decimalPlaces int) (isEqual bool, difference float64) {
    a = roundWithPrecision(a, uint16(decimalPlaces))
    b = roundWithPrecision(b, uint16(decimalPlaces))
    difference = math.Abs(a - b)
    if difference < math.Pow10(-decimalPlaces - 1) {
        isEqual = true
    } else {
        isEqual = false
    }
    
    return isEqual, difference
}

func roundWithPrecision(a float64, decimalPlaces uint16) float64 {
    a *= math.Pow10(int(decimalPlaces))
    a = math.Round(a)
    a /= math.Pow10(int(decimalPlaces))
    return a
}