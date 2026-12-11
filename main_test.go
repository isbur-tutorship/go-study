package main

import "testing"

func BenchmarkFibonacciRec(b *testing.B) {
    for i := 0; i < b.N; i++ {
        FibonacciRec(100)
    }
}

func BenchmarkFibonacciBinet(b *testing.B) {
    for i := 0; i < b.N; i++ {
        FibonacciBinet(100)
    }
}