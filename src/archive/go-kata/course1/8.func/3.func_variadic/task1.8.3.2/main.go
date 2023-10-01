package main

import (
    "fmt"
    "strings"
)

func main() {
    fmt.Println(ConcatenateStrings("*", "a", "b", "c"))
}

func ConcatenateStrings(sep string, strs ...string) string {
    var odd, even []string
    for i, s := range strs {
        if i % 2 == 0 {
            even = append(even, s)
        } else {
            odd = append(odd, s)
        }
    }
    _ = strings.TrimSuffix("", "")
    return fmt.Sprint(
        "even: ", strings.Join(even, sep),
        ", odd: ", strings.Join(odd, sep),
    )
}