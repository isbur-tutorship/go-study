package main

func main() {}

func ReverseString(str string) string {
    initRuneSlice := []rune(str)
    answer := make([]rune, len(initRuneSlice), len(initRuneSlice))
    for i := 0; i < len(initRuneSlice); i++ {
        answer[i] = initRuneSlice[len(initRuneSlice) - i - 1]
    }
    char := '0'
    initRuneSlice[0] = rune(char)
    return string(answer)
}