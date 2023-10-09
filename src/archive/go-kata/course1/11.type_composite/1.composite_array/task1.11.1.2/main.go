package main

import (
    "fmt"
    "runtime"
    "sort"
)

type Number = interface{ int|float64 }

type SortOrder uint8

const (
    Asc SortOrder = iota
    Desc
)

func main() {
    A := [8]int{9, 8, 7, 5, 4, 3, 2, 1}
    B := [8]float64{9.9, 8.8, 7.7, 5.5, 4.4, 3.3, 2.2, 1.1}
    fmt.Println("Sorted Int Array (Descending):", A)
    fmt.Println("Sorted Int Array (Ascending):", sortAscInt(A))
    fmt.Println("Sorted Float Array (Descending):", B)
    fmt.Println("Sorted Float Array (Ascending):", sortAscFloat(B))
    fmt.Println(runtime.Version())
}

func mySort[Value Number](A [8]Value, order SortOrder) [8]Value {
    B := A[:]
    if order == Asc {
        sort.Slice(
            B, 
            func(i, j int) bool {
                return B[i] < B[j]
            },
        )
    } else if order == Desc {
        sort.Slice(
            B,
            func(i, j int) bool {
                return B[i] > B[j]
            },
        )
    }
    copy(A[:], B)
    return A
}

func sortDescInt(A [8]int)[8]int{
    return mySort(A, Desc)
}

func sortAscInt(A [8]int)[8]int{
    return mySort(A, Asc)
}

func sortDescFloat(A [8]float64)[8]float64{
    return mySort(A, Desc)
}

func sortAscFloat(A [8]float64)[8]float64{
    return mySort(A, Asc)
}