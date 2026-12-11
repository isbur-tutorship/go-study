package main

func main() {}

type Number interface{
    int|float64
}

func sum[Value Number](A [8]Value) Value{
    var s Value = 0
    for _, a := range A {
        s += a
    }
    return s
}

func average[Value Number](A [8]Value) float64 {
    return float64(sum(A)) / 8
}

func averageFloat(A [8]float64) float64{
    return average(A)
}

func reverse(A [8]int) [8]int {
    for i := 0; i < 4; i++ {
        A[i], A[7-i] = A[7-i], A[i]
    }
    return A
}