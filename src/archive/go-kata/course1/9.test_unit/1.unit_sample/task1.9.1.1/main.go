package main

func main() {}

func Factorial(n int) int {
    var f int = 1
    for i := 1; i <= n; i++ {
        f *= i
    }
    return f
}