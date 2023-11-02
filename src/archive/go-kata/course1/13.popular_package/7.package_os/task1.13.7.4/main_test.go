package main

import (
    "fmt"
    "testing"
    _ "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    fmt.Println(ExecBin("ls", "-la"))
    defer func() {
        if err := recover(); err != nil {
             fmt.Println("Recovered from panic:", err)   
        }
    }()
    fmt.Println(ExecBin("nonexistent-binary"))
    
}