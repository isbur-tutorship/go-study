package main

import (
    "io"
    "os"
)

func main() {}

func ReadString(filePath string) string {
    file, err := os.Open(filePath)
    if err != nil {
        return ""
    }
    data, err := io.ReadAll(file)
    return string(data)
}