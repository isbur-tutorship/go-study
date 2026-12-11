package main

import (
    "fmt"
    "testing"
    "time"
    _ "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    timeoutFunc := timeout(2 * time.Second)
    since := time.NewTimer(2050 * time.Millisecond)
    for {
        select {
        case <-since.C:
            fmt.Println("Функция не выполнена вовремя")
            return
        default:
            if timeoutFunc() {
                fmt.Println("Функция выполнена вовремя")
                return
            }
        }
    }
}