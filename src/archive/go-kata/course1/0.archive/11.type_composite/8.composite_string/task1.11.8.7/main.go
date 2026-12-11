package main

func main() {}

func ReplaceSymbols(str string, old, new rune) string {
    runeSlice := []rune(str)
    for i, r := range runeSlice {
        if r == old {
            runeSlice[i] = new
        }
    }
    return string(runeSlice)
}