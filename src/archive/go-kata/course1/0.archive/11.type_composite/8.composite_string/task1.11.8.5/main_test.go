package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    assert.Equal(t, "!dlrow ,olleH", ReverseString("Hello, world!")) // Вывод: "!dlrow ,olleH"
    assert.Equal(t, "54321", ReverseString("12345")) // Вывод: "54321"
}