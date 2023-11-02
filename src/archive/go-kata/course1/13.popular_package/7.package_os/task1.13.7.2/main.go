package main

import (
    "bufio"
    "io"
)

func main() {}

func WriteFile(data io.Reader, fd io.Writer) error {
    newDataReader := bufio.NewReader(data)
    actualData := make([]byte, newDataReader.Buffered())
    _, err := newDataReader.Read(actualData)
    if err != nil {
        return err
    }
    _, err = fd.Write(actualData)
    return err
}