package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestInsertToStart(t *testing.T) {
    xs := []int{1, 2, 3}
    xs2 := xs
    result := InsertToStart(xs, 4, 5, 6)
    assert.Equal(t, []int{4, 5, 6, 1, 2, 3}, result)
    assert.Equal(t, xs2, InsertToStart(xs))
}