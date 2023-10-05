package main

func main() {}

func average(xs []float64) float64 {
    s := 0.0
    for _, x := range xs {
        s += x
    }
    s /= float64(len(xs))
    return s
}