package main

func main() {}

func RemoveIDX(xs []int, idx int) []int {
    r := append(xs[:idx], xs[idx+1:]...)
    xs[len(xs)-1]=0
    return r
}