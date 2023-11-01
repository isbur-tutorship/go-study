package main

import (
    "fmt"
    _ "math"
    . "gitlab.com/isbur/mymath"
)

func main() {
    x := 4.0
    y := 2.0

    fmt.Println("Square root of", x, "is", mymath.Sqrt(x))
    fmt.Println("Ceil of", x, "is", mymath.Ceil(x))
    fmt.Println("Floor of", x, "is", mymath.Floor(x))
    fmt.Println("Power of", x, "to", y, "is", mymath.Pow(x, y))
    fmt.Println("Max of", x, "and", y, "is", mymath.Max(x, y))
    fmt.Println("Min of", x, "and", y, "is", mymath.Min(x, y))
}

/*
func Sqrt(x float64) float64 {
    return math.Sqrt(x)
}

func Ceil(x float64) float64 {
    return math.Ceil(x)
}

func Floor(x float64) float64 {
    return math.Floor(x)
}

func Pow(x, y float64) float64 {
    return math.Pow(x, y)
}

func Max(x, y float64) float64 {
    return math.Max(x, y)
}

func Min(x, y float64) float64 {
    return math.Min(x, y)
}

func Abs(x float64) float64 {
    return math.Abs(x)
}

func Yn(a int, b float64) float64 {
    return math.Yn(a, b)
}
*/
