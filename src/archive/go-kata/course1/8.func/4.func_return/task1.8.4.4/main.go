package main

import "fmt"

func main() {
    fmt.Print(CalculateSimpleMovingAverage(2, 1, 2, 3, 4, 5, 6))
}

func CalculateSimpleMovingAverage(period int, data ...float64) []float64 {
    var answer []float64
    for i := period; i < len(data); i++ {
        var s float64 = 0
        for j := i; j < len(data); j++ {
            s += data[j]
        }
        s /= float64(len(data) - i)
        answer = append(answer, s)
    }
    return answer
}