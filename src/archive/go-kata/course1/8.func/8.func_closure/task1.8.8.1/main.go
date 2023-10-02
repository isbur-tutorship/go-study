package main

import "fmt"

func createCounter() func() int {
    var c int = 0
    return func() int {
        c++
        return c
    }
}

func main() {
    counter := createCounter()
    fmt.Println(counter()) // 1
    fmt.Println(counter()) // 2
    fmt.Println(counter()) // 3
}