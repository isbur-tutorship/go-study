package main

import "testing"

func TestFactorial(t *testing.T) {
    if Factorial(0) != 1 {
        t.Error()
    } else if Factorial(1) != 1 {
        t.Error()
    } else if Factorial(5) != 120 {
        t.Error()
    }
}