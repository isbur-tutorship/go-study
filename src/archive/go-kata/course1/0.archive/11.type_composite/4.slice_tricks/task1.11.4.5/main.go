package main

func main() {}

func FilterDividers(xs []int, divider int) []int {
    r := []int{}
    for _, x := range xs {
        if x % divider == 0 {
            r = append(r, x)
        }
    }
    return r
}