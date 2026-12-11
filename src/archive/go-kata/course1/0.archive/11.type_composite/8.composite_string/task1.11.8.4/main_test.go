package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    result := concatStrings("Hello", " ", "world!")
    assert.Equal(t, "Hello world!", result) // Вывод: "Hello world!"
}