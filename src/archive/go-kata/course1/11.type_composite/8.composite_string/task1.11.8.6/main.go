package main

import "strings"

func main() {}

func CountVowels(s string) int {
    vowels := map[rune]bool{
        'а': true,
        'е': true,
        'ё': true,
        'и': true,
        'о': true,
        'у': true,
        'ы': true,
        'э': true,
        'ю': true,
        'я': true,
        'a': true,
        'e': true,
        'i': true,
        'o': true,
        'u': true,
        'y': true,
    }
    s = strings.ToLower(s)
    runeSlice := []rune(s)
    counter := 0
    for _, c := range runeSlice {
        if vowels[c] {
            counter++
        }
    }
    return counter
}