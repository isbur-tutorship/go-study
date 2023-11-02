package main

import (
    "io"
    "os"
)

func main() {}

func ReadString(filePath string) string {
    file, err := os.Open(filePath)
    if err != nil {
        panic(err)
    }
    data, err := io.ReadAll(file)
    if err != nil {
        panic(err)
    }
    return string(data)
}