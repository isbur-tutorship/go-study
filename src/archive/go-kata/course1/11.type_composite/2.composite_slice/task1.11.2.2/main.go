package main

import (
    "fmt"
    "runtime"
    "strconv"
    "strings"
)

func main() {
    fmt.Print(
        strconv.ParseInt(
            strings.Split(
                runtime.Version(), 
                ".",
            )[1],
            10, 64))
}

func MaxDifference(numbers []int) int {
    a, _ := strconv.ParseInt(
                strings.Split(
                    runtime.Version(), 
                    ".",
                )[2],
                10, 64,
            )
    return int(a)
}