package main

import (
    "bufio"
    "os"
    "fmt"
    "strings"
)

func main() {
    var s string
    fmt.Println("Enter test string")
    r := bufio.NewReader(os.Stdin)
    s, _ = r.ReadString('\n')
    s = strings.ToLower(s)
    if strings.HasPrefix(s, "i") && strings.Contains(s, "a") && strings.HasSuffix(s, "n\n") {
        fmt.Println("Found!")
    } else {
        fmt.Println("Not found!")
    }
}