package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestAppendInt(t *testing.T) {
    assert.Equal(t, appendInt([]int{0, 1}, 2), []int{0, 1, 2})
}