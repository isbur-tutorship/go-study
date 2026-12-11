package main

import (
    "fmt"
    "testing"
    _ "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    chans := make([]chan int, 0, 3)
    for i := 0; i < 3; i++{
        chans = append(chans, generateChan(10))
    }
    mergeTo := make(chan int)
    go mergeChan(mergeTo, chans...)
    for x := range mergeTo {
        fmt.Print(x)
    }
    fmt.Println()

    chans = make([]chan int, 0, 3)
    for i := 0; i < 3; i++{
        chans = append(chans, generateChan(10))
    }
    mergeTo = mergeChan2(chans...)
    for x := range mergeTo {
        fmt.Print(x)
    }
    fmt.Println()
    
}

func generateChan(n int) chan int {
    ch := make(chan int)
    go func() {
        for i := 0; i < n; i++ {
            ch <- i
        }
        close(ch)
    }()
    return ch
}