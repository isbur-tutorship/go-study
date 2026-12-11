package main

import (
    "fmt"
)

func GenDisplaceFn(a, v0, s0 float64) func(float64) float64 {
    return func(t float64) float64 {
        return a*t*t/2 + v0*t + s0
    }
}

func main() {
    fmt.Println("Enter the acceleration, initial velocity, and initial displacement:")
    var a, v0, s0 float64
    fmt.Scan(&a, &v0, &s0)
    
    fmt.Println("Enter the time moment:")
    var t float64
    fmt.Scan(&t)
    
    fn := GenDisplaceFn(a, v0, s0)
    fmt.Println("Displacement is", fn(t))
}
    