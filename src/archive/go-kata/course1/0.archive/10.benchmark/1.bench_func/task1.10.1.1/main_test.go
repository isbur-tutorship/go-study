package main

import(
    "testing"
)

func TestFibonacci(t *testing.T) {
    type TestData = struct {
        input, output int
    }
    testCases := []TestData{
        {5, 5},
        {6, 8},
        {7, 13},
        {8, 21},
        {9, 34},
        {10, 55},
    }
    for _, tc := range testCases {
        result := Fibonacci(tc.input)
        if tc.output != result {
            t.Error("Expected:", tc.output, "got:", result)
        }
    }
}

func BenchmarkFibonacci(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Fibonacci(0)
    }
}