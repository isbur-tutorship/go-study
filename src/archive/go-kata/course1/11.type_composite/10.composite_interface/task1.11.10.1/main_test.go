package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    var i interface{} = 42
    assert.Equal(t, "int", getType(i)) // Вывод: "int"

    var j interface{} = "Hello, World!"
    assert.Equal(t, "string", getType(j)) // Вывод: "string"

    var k interface{} = []int{1, 2, 3}
    assert.Equal(t, "[]int", getType(k)) // Вывод: "[]int"

    var l interface{} = interface{}(nil)
        assert.Equal(t, "Пустой интерфейс", getType(l)) // Вывод: "Пустой интерфейс"
}