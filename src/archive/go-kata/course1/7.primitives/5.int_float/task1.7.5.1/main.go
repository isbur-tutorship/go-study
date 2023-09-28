package main

import (
    "fmt"
    "math"
    "strconv"
    "unsafe"
)

func main() {
    fmt.Println(binaryStringToFloat("00111110001000000000000000000000"))
}

func binaryStringToFloat(binary string) float32 {
    var number uint32
    var t uint64
    // Преобразование строки в двоичной системе в целочисленное представление
    t, err := strconv.ParseUint(binary, 2, 32)
    if err != nil {
        fmt.Println("Please check your input")
        return float32(math.NaN())
    }
    number = uint32(t)
    // Преобразование целочисленного представления в число с плавающей точкой
    floatNumber := *(*float32)(unsafe.Pointer(&number))
    return floatNumber
}