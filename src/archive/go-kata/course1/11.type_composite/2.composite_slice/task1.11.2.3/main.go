package main

func main() {}

func bitwiseXOR(n, res int) int {
    return n ^ res
}

func findSingleNumber(numbers []int) int {
    numberOccurencies := make(map[int]int)
    for _, x := range numbers {
        numberOccurencies[x] = 0
    }
    for _, x := range numbers {
        numberOccurencies[x] += 1
    }
    for x, counter := range numberOccurencies{
        if bitwiseXOR(counter, 1) == 0 {
            return x
        }
    }
    return 0
}