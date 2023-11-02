package main

import (
    "os"
    "strings"
    "testing"
    _ "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    filePath := "file.txt"
    // Открываем файл для записи
    file, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
    if err != nil {
        return
    }
    defer file.Close() // отложенная функция закрытия дескриптора файла

    err = WriteFile(strings.NewReader("Hello, World!"), file)
    if err != nil {
        t.Error("Ошибка при записи файла:", err)
    }
    return
}