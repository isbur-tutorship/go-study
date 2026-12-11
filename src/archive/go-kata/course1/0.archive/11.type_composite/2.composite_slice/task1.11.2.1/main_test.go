package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestGetSubSlice(t *testing.T) {
    numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
    subSlice := getSubSlice(numbers, 2, 6)
    assert.Equal(t, subSlice, []int{3, 4, 5, 6})
}