package main

import (
    "io"
)

func main() {}

func WriteFile(data io.Reader, fd io.Writer) error {
    actualData, err := io.ReadAll(data)
    if err != nil {
        return err
    }
    _, err = fd.Write(actualData)
    if err != nil {
        return err
    }
    return nil
}