package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestRemoveIDX(t *testing.T) {
    slice0 := []int{0,1,3,4}
    slice0_2 := append(slice0, 0)
    slice1 := []int{0,1,2,3,4}
    slice2 := RemoveIDX(slice1, 2)
    assert.Equal(t, slice0_2, slice1)
    assert.Equal(t, slice0, slice2)
    assert.Equal(t, []int{}, RemoveIDX([]int{}, 4))
    assert.Equal(t, []int{}, RemoveIDX(slice1, 10))
}