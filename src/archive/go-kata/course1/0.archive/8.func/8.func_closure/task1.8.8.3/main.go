package main

import "fmt"

func adder(initial int) func(int) int {
    return func(n int) int {
        return n + initial
    }
}

func main() {
    // пример использования функции adder
    addTwo := adder(2)
    result := addTwo(3)
    fmt.Println(result) // выводит 5
}