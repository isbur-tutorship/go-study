package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestFilterDividers(t *testing.T) {
    A := []int{1,2,3,4,5,6}
    B := []int{2, 4, 6}
    assert.Equal(t, B, FilterDividers(A, 2))
}