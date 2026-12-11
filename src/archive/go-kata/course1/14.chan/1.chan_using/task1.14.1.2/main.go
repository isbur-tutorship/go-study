package main

import "fmt"

func main() {
    ch := generateData(10)
    for x := range ch {
        fmt.Println(x)
    }
}

func generateData(n int) chan int {
    ch := make(chan int)
    go func() {
        for i := 0; i < n; i++ {
            ch <- i
        }
        close(ch)
    }()
    return ch
}