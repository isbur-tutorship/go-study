package main

import (
    "fmt"
    "testing"
    _ "github.com/stretchr/testify/assert"
    "time"
)

func Test(t *testing.T) {
    ticker := time.NewTicker(1 * time.Second)

    data := NotifyEvery(ticker, 5*time.Second, "Таймер сработал")

    for v := range data {
        fmt.Println(v)
    }

    fmt.Println("Программа завершена")
}