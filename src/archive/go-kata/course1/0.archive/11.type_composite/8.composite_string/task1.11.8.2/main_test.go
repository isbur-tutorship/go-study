package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    s := "Hello, World!"
    header := getStringHeader(s)
    assert.Equal(t, 13, header.Len)
}