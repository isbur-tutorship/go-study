package main

import "strings"

func main() {}

func countRussianLetters(s string) map[rune]int {
    runeSlice := []rune(strings.ToLower(s))
    counts := make(map[rune]int)
    for _, char := range runeSlice {
        if isRussianLetter(char) {
            counts[char] += 1
        }
    }

    return counts
}

func isRussianLetter(char rune) bool {
    const alphabet = "абвгдеёжзийклмнопрстуфхцчшщъыьэюя"
    return strings.Contains(alphabet, string(char))
}