package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestMySort(t *testing.T) {
    A := [8]int{1,2,3,4,5,6,7,8}
    B := [8]int{8,7,6,5,4,3,2,1}
    C := [8]float64{1, 2, 3, 4, 5, 6, 7, 8}
    D := [8]float64{8, 7, 6, 5, 4, 3, 2, 1}
    assert.Equal(t, mySort(A, Desc), B)
    assert.Equal(t, mySort(B, Asc), A)
    assert.Equal(t, sortAscInt(B), A)
    assert.Equal(t, sortAscFloat(D), C)
    assert.Equal(t, sortDescInt(A), B)
    assert.Equal(t, sortDescFloat(C), D)
}