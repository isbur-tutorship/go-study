package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    assert.Equal(t, 15, Operate(Sum, 1, 2, 3, 4, 5))          // Вывод: 15
    assert.InDelta(t, 16.5, Operate(Sum, 1.1, 2.2, 3.3, 4.4, 5.5), 0.01) // Вывод: 16.5
    assert.Equal(t, "Hello, World!", Operate(Concat, "Hello, ", "World!"))
    assert.Equal(t, nil, Sum(interface{}(nil)))
    assert.Equal(t, "Hello, World!", sum("Hello, ", "World!"))
    assert.Equal(t, "Hello, World!", Sum("Hello, ", "World!"))
}