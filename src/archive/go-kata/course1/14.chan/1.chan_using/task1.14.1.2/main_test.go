package main

import (
    "fmt"
    "testing"
    _ "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    ch := generateData(10)
    for x := range ch {
        fmt.Println("       ", x)
    }
    fmt.Println("        ")
}