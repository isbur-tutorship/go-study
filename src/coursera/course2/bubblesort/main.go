package main

import (
    "fmt"
)

func main() {
    arr := make([]int, 10)
    fmt.Println("Enter 10 integers:")
    for i := 0; i < 10; i++ {
        fmt.Scan(&arr[i])
    }

    BubbleSort(arr)

    fmt.Println("Sorted array:")
    for _, num := range arr {
        fmt.Print(num, " ")
    }
    fmt.Println()
}

func BubbleSort(arr []int) {
    for i := 0; i < len(arr)-1; i++ {
        for j := 0; j < len(arr)-i-1; j++ {
            if arr[j] > arr[j+1] {
                Swap(arr, j)
            }
        }
    }
}

func Swap(arr []int, i int) {
    arr[i], arr[i+1] = arr[i+1], arr[i]
}