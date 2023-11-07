package main

import (
    "strings"
)

func main() {}

func filterSentence(sentence string, filter map[string]bool) string {
    textSlice := strings.Split(sentence, " ")
    counter := 0
    for _, word := range textSlice {
        if filter[word] {
            continue
        }
        textSlice[counter] = word
        counter++
    }
    return strings.Join(textSlice[:counter], " ")
}