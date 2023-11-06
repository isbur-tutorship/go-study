package main

import (
    "strings"
)

func main() {}

func createUniqueText(text string) string {
    textSlice := strings.Split(text, " ")
    textMap := make(map[string]bool)
    answerSlice := make([]string, 0)
    for _, word := range textSlice{
        if textMap[word] == true {
            continue
        }
        textMap[word] = true
        answerSlice = append(answerSlice, word)
    }
    return strings.Join(answerSlice, " ")
}