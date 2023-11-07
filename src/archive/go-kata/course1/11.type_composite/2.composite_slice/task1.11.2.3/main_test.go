package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestFindSingleNumber(t *testing.T) {
    numbers := []int{1, 2, 3, 4, 5, 4, 3, 2, 1}
	singleNumber := findSingleNumber(numbers)
	assert.Equal(t, singleNumber, 5)
    numbers2 := []int{1, 2, 3, 4, 5, 5, 4, 3, 2, 1}
    assert.Equal(t, findSingleNumber(numbers2), 0)
}