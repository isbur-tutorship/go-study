package main

import (
    "os"
    "testing"
    _ "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    err := WriteFile("file.txt", []byte("Hello, World!"), os.FileMode(0644))
    if err != nil {
        t.Error(err)
    }
}