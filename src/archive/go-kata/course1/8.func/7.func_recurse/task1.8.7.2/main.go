package main

func main() {}

func Fibonacci(n int) int {
    if n == 1 || n == 0 {
        return 1
    }
    return Fibonacci(n - 1) + Fibonacci(n - 2)
}