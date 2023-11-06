package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    result := ReplaceSymbols("Hello, world!", 'o', '0')
    // result должно быть равно "Hell0, w0rld!"
    assert.Equal(t, "Hell0, w0rld!", result)
}