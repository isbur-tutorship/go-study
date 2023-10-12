package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/brianvoe/gofakeit/v6"
)

func Test(t *testing.T) {
    gofakeit.Seed(1)
    animals := getAnimals()
    answer := []Animal{Animal{Type:"ferret", Name:"Mister Miyagi", Age:2}, Animal{Type:"swan", Name:"Salsa", Age:1}, Animal{Type:"frog", Name:"Scrappy", Age:7}}
    assert.Equal(t, answer, animals)
    assert.Equal(t, "Тип: ferret, Имя: Mister Miyagi, Возраст: 2\nТип: swan, Имя: Salsa, Возраст: 1\nТип: frog, Имя: Scrappy, Возраст: 7\n", preparePrint(animals))
}