package main

func main() {}

func FindMaxAndMin(n ...int) (int, int) {
    if len(n) == 0 {
        return 0, 0
    }
    var max, min int = n[0], n[0]
    for i := range n {
        if n[i] > max {
            max = n[i]
        }
        if n[i] < min {
            min = n[i]
        }
    }
    return max, min
}