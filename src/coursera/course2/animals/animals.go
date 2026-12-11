package main

import (
    "fmt"
)

type Animal struct {
    Food, Locomotion, Sound string
}

func (a Animal) Eat() {
    fmt.Println(a.Food)
}

func (a Animal) Move() {
    fmt.Println(a.Locomotion)
}

func (a Animal) Speak() {
    fmt.Println(a.Sound)
}

func (a Animal) Dispatch(s string) {
    switch s {
        case "eat":    
            a.Eat()
        case "move":
            a.Move()
        case "speak":
            a.Speak()
    }
}

func main() {
    var animals = map[string]Animal{
        "cow": {"grass", "walk", "moo"},
        "bird": {"worms", "fly", "peep"},
        "snake": {"mice", "slither", "hsss"},
    }
    for {
        fmt.Print("> ")
        var animal, action string
        fmt.Scan(&animal, &action)
        animals[animal].Dispatch(action)
    }
}