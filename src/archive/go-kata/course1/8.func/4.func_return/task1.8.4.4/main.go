package main

import "fmt"

func main() {
    fmt.Print(CalculateSimpleMovingAverage(3, 1, 2, 3, 4, 5, 6, 7))
}

func CalculateSimpleMovingAverage(period int, data ...float64) []float64 {
    var answer []float64
    var s float64 = 0
    for i := 0; i < len(data); i++ {
        s += data[i]
        if (i + 1) % period == 0 {
            answer = append(answer, s / float64(period))
            s = 0
        }
    }
    return answer
}