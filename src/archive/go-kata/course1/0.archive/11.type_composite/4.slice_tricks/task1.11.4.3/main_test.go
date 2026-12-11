package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestRemoveExtraMemory(t *testing.T) {
    assert.Equal(t, cap(RemoveExtraMemory(make([]int, 3, 6))), 3)
}