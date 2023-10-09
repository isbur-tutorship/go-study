package main

func main() {}

func InsertAfterIDX(xs []int, idx int, x... int) []int {
    return append(
        append(
            append([]int{}, xs[:idx+1]...),
            x...),
        xs[idx+1:]...,
    )
}