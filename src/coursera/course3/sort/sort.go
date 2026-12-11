package main

import (
    "bufio"
	"fmt"
    "os"
	"sort"
    "strconv"
    "strings"
    "unsafe"
)

const MAX_INT = 1 << (unsafe.Sizeof(int(1)) * 8 - 1) - 1

func main() {
    fmt.Println("Enter a series of integers separated by spaces:")
    scanner := bufio.NewReader(os.Stdin)
    input, _ := scanner.ReadString('\n')
    input = strings.TrimSpace(input)
    strSlice := strings.Split(input, " ")
    intSlice := make([]int, len(strSlice))
    for i, str := range strSlice {
        intSlice[i], _ = strconv.Atoi(str)
    }
    
    if len(intSlice) < 4 {
        fmt.Println("Not enough numbers to sort.")
        return
    }

    // Divide slice into four parts and sort each inside a goroutine
    intChans := make([]chan int, 4)
    thereIsNextChans := make([]chan bool, 4)
    for i := 0; i < 4; i++ {
        intChans[i] = make(chan int)
        thereIsNextChans[i] = make(chan bool)
    }
    delta := len(intSlice) / 4
    for i := 0; i < 3; i++ {
        go sortSubSlice(
            intSlice[i*delta:(i+1)*delta],
            intChans[i],
            thereIsNextChans[i],
            i,
        )
    }
    go sortSubSlice(
        intSlice[3*delta:],
        intChans[3],
        thereIsNextChans[3],
        3,
    )

    // Merge sorted slices
    answer := make([]int, len(intSlice))
    answerI := 0
    buf := make([]int, 4)
    for i := 0; i < 4; i++ {
        buf[i] = <-intChans[i]
    }
    flags := []bool{true, true, true, true}
    for allChansAreEmptyFlag := true; allChansAreEmptyFlag; {
        minFromBuf := findMin(buf)
        answer[answerI] = minFromBuf
        answerI++
        nextBufI := findIndex(buf, minFromBuf)
        if <-thereIsNextChans[nextBufI] {
            buf[nextBufI] = <-intChans[nextBufI]
        } else {
            flags[nextBufI] = false
            buf[nextBufI] = MAX_INT
            if allFalse(flags) {
                allChansAreEmptyFlag = false
            }
        }
    }
    
    fmt.Println("Sorted slice:", answer)
}


func sortSubSlice(xs []int, answer chan int, thereIsNext chan bool, i int)  {
    fmt.Println("Sorting slice", xs, "inside goroutine number", i)
    sort.Ints(xs)
    for i := 0; i < len(xs) - 1; i++ {
        answer <- xs[i]
        thereIsNext <- true
    }
    answer <- xs[len(xs) - 1]
    thereIsNext <- false
    close(answer)
}


func findMin(xs []int) int {
    var min int = MAX_INT
    for _, x := range xs {
        if x < min {
            min = x
        }
    }
    return min
}


func findIndex(xs []int, x int) int {
    for i, y := range xs {
        if x == y {
            return i
        }
    }
    return -1
}


func allFalse(xs []bool) bool {
    flag := true
    for _, x := range xs {
        if x {
            flag = false
            break
        }
    }
    return flag
}