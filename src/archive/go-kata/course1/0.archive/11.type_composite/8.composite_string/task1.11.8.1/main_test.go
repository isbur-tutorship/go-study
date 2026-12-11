package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    // Пример использования функции countBytes
    bytes := countBytes("Привет, мир!")
    assert.Equal(t, 21, bytes) // Вывод: 21

    // Пример использования функции countSymbols
    symbols := countSymbols("Привет, мир!")
    assert.Equal(t, 12, symbols) // Вывод: 12
}