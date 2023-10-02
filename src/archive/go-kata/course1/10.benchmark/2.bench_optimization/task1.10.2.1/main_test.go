package main

import(
    "testing"
)

func BenchmarkFibonacciDP(b *testing.B) {
    for i := 0; i<b.N; i++ {
        fibonacciDP(1000)
    }
}

func BenchmarkFibonacciBinet(b *testing.B) {
    for i := 0; i<b.N; i++ {
        fibonacciFormula(1000)
    }
}

func TestFibonacciDP(t *testing.T) {
    type TestData = struct {
        input, output int
    }
    testCases := []TestData{
        {0, 0},
        {1, 1},
        {5, 5},
        {6, 8},
        {7, 13},
        {8, 21},
        {9, 34},
        {10, 55},
    }
    for _, tc := range testCases {
        result := fibonacciDP(tc.input)
        if tc.output != result {
            t.Error("Expected:", tc.output, "got:", result)
        }
    }
}

func TestFibonacciBinet(t *testing.T) {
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
        result := fibonacciFormula(tc.input)
        if tc.output != result {
            t.Error("Expected:", tc.output, "got:", result)
        }
    }
}

func TestMain(t *testing.T){
    main()
}