package main

import (
    "os"
)

func main() {}

func WriteFile(filePath string, data []byte, perm os.FileMode) error {
    file, err := os.Create(filePath)
    if err != nil {
        return err
    }
    _, err = file.Write(data)
    if err != nil {
        return err
    }
    err = file.Chmod(perm)
    return err
}