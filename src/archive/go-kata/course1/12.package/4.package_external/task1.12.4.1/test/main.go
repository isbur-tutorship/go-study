package main

import (
    "fmt"
    . "gitlab.com/isbur/mymath"
)

func main() {
    x := 4.0
    y := 2.0

    fmt.Println("Square root of", x, "is", Sqrt(x))
    fmt.Println("Ceil of", x, "is", Ceil(x))
    fmt.Println("Floor of", x, "is", Floor(x))
    fmt.Println("Power of", x, "to", y, "is", Pow(x, y))
    fmt.Println("Max of", x, "and", y, "is", Max(x, y))
    fmt.Println("Min of", x, "and", y, "is", Min(x, y))
}

