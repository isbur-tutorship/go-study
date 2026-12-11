package main

func main() {}

func countUniqueUTF8Chars(s string) int {
    runeSlice := []rune(s)
    uniqueRunes := make(map[rune]bool)
    for _, char := range runeSlice {
        uniqueRunes[char] = true
    }
    var counter int
    for _, presence := range uniqueRunes {
        if presence {
            counter++
        }
    }
    return counter
}