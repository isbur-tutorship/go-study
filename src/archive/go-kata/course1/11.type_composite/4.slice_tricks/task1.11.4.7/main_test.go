package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestPop(t *testing.T) {
    A := []int{1}
    b, C := Pop(A)
    assert.Equal(t, 1, b)
    assert.Equal(t, []int{}, C)
}