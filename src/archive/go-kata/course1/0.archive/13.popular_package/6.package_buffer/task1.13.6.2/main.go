package main

import (
    "bufio"
    "bytes"
)

func main() {}

func getScanner(b *bytes.Buffer) *bufio.Scanner {
    return bufio.NewScanner(b)
}