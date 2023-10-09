package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestTest(t *testing.T) {
    assert.Equal(t, MaxDifference([]int{1, 2, -5, 4, 5}), 10)
    assert.Equal(t, MaxDifference(nil), -1)
}