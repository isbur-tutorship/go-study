package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestShift(t *testing.T) {
    xs := []int{1, 2, 3, 4, 5}
    firstElement, shiftedSlice := Shift(xs)
    assert.Equal(t, 1, firstElement) // Вывод: 1
    assert.Equal(t, []int{5, 1, 2, 3, 4}, shiftedSlice)
    f, s := Shift([]int{})
    assert.Equal(t, 0, f)
    assert.Equal(t, []int{}, s)
}