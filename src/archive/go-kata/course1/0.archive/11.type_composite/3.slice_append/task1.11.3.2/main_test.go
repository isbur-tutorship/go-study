package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestAppendInt(t *testing.T) {
    A := []int{0, 1}
    appendInt(&A, 2)
    assert.Equal(t, A, []int{0, 1, 2})
}