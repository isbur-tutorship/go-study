package main

import (
    "io"
    "os"
)

func main() {}

func ReadString(filePath string) string {
    file, _ := os.Open(filePath)
    /*if err != nil {
        return ""
    }*/
    data, _ := io.ReadAll(file)
    return string(data)
}