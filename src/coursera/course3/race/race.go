package main

import (
	"fmt"
    "sync"
)

func main() {
    for i := 0; i < 10; i++ {
        printData()
    }
}


func printData() {
    var wg sync.WaitGroup
    out := make(chan int)
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func() {
            for j := 0; j < 3; j++ {
                out <- j
            }
            wg.Done()
        }()
    }
    go func() {
        wg.Wait()
        close(out)
    }()

    for x := range out {
        fmt.Print(x)
    }
    fmt.Println()
}
