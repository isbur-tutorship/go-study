package main

func main() {}

func RemoveIDX(xs []int, idx int) []int {
    if len(xs) == 0 {
        return []int{}
    } else if idx < 0 || idx >= len(xs) {
        return []int{}
    }
    r := append(xs[:idx], xs[idx+1:]...)
    xs[len(xs)-1]=0
    return r
}