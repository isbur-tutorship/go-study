package main

import (
    "bufio"
    "bytes"
)

func main() {}

func getReader(b *bytes.Buffer) *bufio.Reader {
    return bufio.NewReader(b)
}