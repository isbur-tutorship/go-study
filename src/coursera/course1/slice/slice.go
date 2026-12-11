package main

import (
    "fmt"
    "strconv"
)

func main() {
    var slice []int
    for {
        var s string
        fmt.Println("Enter a number:")
        fmt.Scan(&s)
        x, err := strconv.Atoi(s)
        if err != nil {
            if s == "X" {
                return
            }
            continue
        }
        var flag bool = true
        for i, item := range slice {
            if x < item {
                slice = append(slice[:i], append([]int{x}, slice[i:]...)...)
                flag = false
                break
            }
        }
        if flag {
            slice = append(slice, x)
        }
        fmt.Println(slice)
    }
}