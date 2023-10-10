package main

func main() {}

func Shift(xs []int) (int, []int) {
    if len(xs) == 0 {
        return 0, xs
    }
    return xs[0], append(    // small bonus
        []int{xs[len(xs) - 1]}, // Create new slice with the last element of initital slice
        xs[:len(xs) - 1]..., // and append the first n-1 items to it...
    )
}