package main

import "strings"

func main() {}

func CountWordsInText(txt string, words []string) map[string]int {
    wordsMap := make(map[string]int, len(words))
    for _, word := range words {
        wordsMap[word] = strings.Count(txt, word)
    }
    return wordsMap
}