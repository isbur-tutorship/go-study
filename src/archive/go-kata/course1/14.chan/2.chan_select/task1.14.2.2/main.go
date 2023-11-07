package main

import "time"

func main() {}

func timeout(timeout time.Duration) func() bool {
    return func() bool {
        select {
            case <-time.After(timeout):
                return true
            default:
                return false
        }
    }
}