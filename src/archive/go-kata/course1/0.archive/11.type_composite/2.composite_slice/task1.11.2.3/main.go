package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4, 5, 4, 3, 2, 1}
	singleNumber := findSingleNumber(numbers)
	fmt.Println(singleNumber) // 5
}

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