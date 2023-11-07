package main

import "sync"

func main() {}

func mergeChan(mergeTo chan int, from ...chan int) {
    var wg sync.WaitGroup
    for _, ch := range from {
        wg.Add(1)
        go func(ch chan int) {
            for x := range ch {
                mergeTo <- x
            }
            wg.Done()
        }(ch)
    }
    go func() {
        wg.Wait()
        close(mergeTo)
    }()
}

func mergeChan2(chans ...chan int) chan int {
    var wg sync.WaitGroup
    mergeTo := make(chan int)
    for _, ch := range chans {
        wg.Add(1)
        go func(ch chan int) {
            for x := range ch {
                mergeTo <- x
            }
            wg.Done()
        }(ch)
    }
    go func() {
        wg.Wait()
        close(mergeTo)
    }()
    return mergeTo
}