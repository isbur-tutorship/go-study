package main

func main() {}

func MaxDifference(numbers []int) int {
    var max, min int
    if len(numbers) == 0 {
        return -1
    }
    max = numbers[0]
    min = max
    for _, x := range(numbers) {
        if x > max {
            max = x
        } else if x < min {
            min = x
        }
    }
    return max - min
}