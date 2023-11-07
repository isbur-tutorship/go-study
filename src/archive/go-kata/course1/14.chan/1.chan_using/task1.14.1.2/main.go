package main

import (
    "math/rand"
    "time"
)

func main() {}

func generateData(n int) chan int {
    ch := make(chan int)
    rand.Seed(time.Now().UnixNano())
    go func() {
        for i := 0; i < n; i++ {
            ch <- rand.Int()
        }
        close(ch)
    }()
    return ch
}