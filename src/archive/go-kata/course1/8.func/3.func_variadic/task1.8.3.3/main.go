package main

import "fmt"

func main() {
    PrintNumbers(1,2,3)
}

func PrintNumbers (strs ...int) {
    for _, s := range strs {
        fmt.Println(s)
    }
}