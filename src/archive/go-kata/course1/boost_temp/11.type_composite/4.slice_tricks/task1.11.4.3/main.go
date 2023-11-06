package main

func main() {}

func RemoveExtraMemory(xs []int) []int {
    A := make([]int, len(xs))
    copy(A, xs)
    return A
}