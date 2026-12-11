package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestCut(t *testing.T) {
    xs := []int{1, 2, 3, 4, 5}
    result := Cut(xs, 1, 3)
    assert.Equal(t, []int{2, 3, 4}, result)
    assert.Equal(t, []int{}, Cut(nil, 0, 0))
    assert.Equal(t, []int{}, Cut(xs, -5, -1))
    assert.Equal(t, []int{}, Cut(xs, 2, 0))
    assert.Equal(t, []int{}, Cut(xs, 6, 7))
}