package main

import "time"

func main() {}

func timeout(timeout time.Duration) func() bool {
    ch := time.After(timeout)
    return func() bool {
        select {
            case <- ch:
                return true
            default:
                return false
        }
    }
}