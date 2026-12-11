package main

import (
    "fmt"
    "unsafe"
)

const maxInt int = 1 << (unsafe.Sizeof(int(1)) * 8 - 1) - 1

func main (){
    fmt.Println(maxInt)
}