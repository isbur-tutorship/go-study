package main

import "fmt"

func main() {}

func bitwiseAnd(a, b int) int {
    res := a & b
    fmt.Println("a & b =", res)
    return res
}

func bitwiseOr(a, b int) int {
    res := a | b
    fmt.Println("a | b =", res)
    return res
}

func bitwiseXor(a, b int) int {
    res := a ^ b
    fmt.Println("a ^ b =", res)
    return res
}

func bitwiseLeftShift(a, b int) int {
    res := a << b
    fmt.Println("a << b =", res)
    return res
}

func bitwiseRightShift(a, b int) int {
    res := a >> b
    fmt.Println("a >> b =", res)
    return res
}