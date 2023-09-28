package main

import (
    "fmt"
    "math"
)

var CalculateCircleArea func(radius float64) float64 = func(radius float64) float64 {
    return math.Pi * radius * radius
}
var CalculateRectangleArea func(width, height float64) float64  = func(width, height float64) float64 {
    return width * height
}
var CalculateTriangleArea func(base, height float64) float64 = func(base, height float64) float64 {
    return base * height / 2
}

func main() {
fmt.Println(CalculateCircleArea(2/math.Sqrt(math.Pi)))
}

