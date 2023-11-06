package main

import (
    "fmt"
    "github.com/brianvoe/gofakeit/v6"
)

func main() {}

// Пример кода
type Animal struct {
    Type   string
    Name   string
    Age    int
}

func getAnimals() []Animal {
    r := []Animal{}
    for i := 0; i < 3; i++ {
        r = append(r, Animal{
            gofakeit.Animal(),
            gofakeit.PetName(),
            gofakeit.Number(1, 10),
        })
    }
    return r
}

func preparePrint(animals []Animal) string {
    s := ""
    for _, animal := range animals {
        s += fmt.Sprintf("Тип: %s, Имя: %s, Возраст: %d\n", animal.Type, animal.Name, animal.Age)
    }
    return s
}