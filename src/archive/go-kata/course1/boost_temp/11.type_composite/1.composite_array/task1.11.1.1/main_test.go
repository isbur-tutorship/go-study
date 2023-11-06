package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestSum(t *testing.T) {
    xs := [8]int{1, 2, 3, 4, 5, 6, 7, 8}
    assert.Equal(t, sum(xs), 36)
}

func TestAverage(t *testing.T) {
    xs := [8]int{1, 2, 3, 4, 5, 6, 7, 8}
    assert.InDelta(t, average(xs), 4.5, 1e-10)
}

func TestAverageFloat(t *testing.T) {
    ys := [8]float64{1.5, 2.5, 3.5, 4.5, 5.5, 6.5, 7.5, 8.5}
    assert.InDelta(t, averageFloat(ys), 5, 1e-10)
}

func TestReverse(t *testing.T) {
    xs := [8]int{1, 2, 3, 4, 5, 6, 7, 8}
    ys := [8]int{8, 7, 6, 5, 4, 3, 2, 1}
    assert.Equal(t, reverse(xs), ys)
}