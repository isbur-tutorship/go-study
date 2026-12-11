package main

import ( 
    "math/rand"
    "strings"
)
func main() {}

func generateActivationKey() string {
    parts := make([]string, 4, 4)
    for i := 0; i < 4; i++ {
        parts[i] = GenerateRandomString(4)
    }
    return strings.Join(parts, "-")
}

func GenerateRandomString(length int) string {
    const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
    b := strings.Builder{}
    b.Grow(length)
    for i := 0; i < length; i++ {
        b.WriteByte(letters[rand.Intn(len(letters))])
    }
    return b.String()
}