package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestInsertAfeterIDX(t *testing.T) {
    xs := []int{1, 2, 3, 4, 5}
    result := InsertAfterIDX(xs, 2, 6, 7, 8)
    assert.Equal(t, []int{1,2,3,6,7,8,4,5}, result)
}