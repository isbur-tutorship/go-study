package main

import "bytes"

func main() {}

func getDataString(b *bytes.Buffer) string {
    return b.String()
}