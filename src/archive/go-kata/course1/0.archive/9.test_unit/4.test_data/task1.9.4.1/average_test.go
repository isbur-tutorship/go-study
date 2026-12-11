package main

import (
    "github.com/stretchr/testify/assert"
    "math/rand"
    "testing"
)

func TestAverage(t *testing.T) {
    type testCase = struct{
        input []float64
        output float64
    }
    testCases := []testCase{}
    for i := 0; i < 10; i++ {
        slice := generateSlice(rand.Intn(80))
        answer := average2_0(slice)
        testCases = append(
            testCases,
            testCase{slice, answer},
        )
    }
    for _, tc := range testCases{
        assert.InDelta(t, tc.output, average(tc.input), 1e-10)
    }
}

func average2_0(xs []float64) float64 {
    var s float64 = 0
    for _, x := range xs {
        s += x / float64(len(xs))
    }
    return s
}

func generateSlice(size int) []float64 {
    answer := []float64{}
    for i := 0; i < size; i++ {
        answer = append(answer, rand.Float64())
    }
    return answer
}