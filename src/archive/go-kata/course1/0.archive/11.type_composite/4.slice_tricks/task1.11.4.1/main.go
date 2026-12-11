package main

func main() {}

func Cut(xs []int, start, end int) []int {
    if len(xs) == 0 {
        return []int{}
    } else if end < 0 || start < 0 {
        return []int{}
    } else if start > len(xs) - 1 || end > len(xs) - 1 {
        return []int{}
    } else if start > end {
        return []int{}
    }
    return xs[start:end+1]
}