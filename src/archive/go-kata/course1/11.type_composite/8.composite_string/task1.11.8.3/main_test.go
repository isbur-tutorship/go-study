package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    s := "Привет, мир!"
    a := getBytes(s)
    b := getRunes(s)
    assert.Equal(t, 21, len(a))
    assert.Equal(t, 12, len(b))
}