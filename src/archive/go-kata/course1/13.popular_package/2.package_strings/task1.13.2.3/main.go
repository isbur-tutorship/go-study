package main

import ( 
    "math/rand"
    "strings"
)

func main() {}

func GenerateRandomString(length int) string {
    const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
    b := strings.Builder{}
    b.Grow(length)
    for i := 0; i < length; i++ {
        b.WriteByte(letters[rand.Intn(len(letters))])
    }
    return b.String()
}