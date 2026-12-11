package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    count := CountVowels("Привет, мир!")
    assert.Equal(t, 3, count)
}