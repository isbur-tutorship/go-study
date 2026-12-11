package main

import (
	"fmt"
)

func main() {
	A := []int{1,2,3,4,5}
    var odd, even int
    for i := 0; i < len(A); i++ {
        if A[i] % 2 == 0 {
            even += A[i]
        } else {
            odd += A[i]
        }
    }
    fmt.Println("odd:", odd)
    fmt.Println("even:", even)
}
