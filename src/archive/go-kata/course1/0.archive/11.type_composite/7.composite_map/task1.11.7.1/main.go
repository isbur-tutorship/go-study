package main

import (
    "strings"
)

func main() {}

func countWordOccurrences(text string) map[string]int {
    ans := make(map[string]int)
    textSlice := strings.Split(text, " ")
    for _, word := range textSlice {
        ans[word] += 1
    }
    return ans
}