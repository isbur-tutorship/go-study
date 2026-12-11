package main

import (
    "fmt"
)


type Animal interface {
    Eat()
    Move()
    Speak()
}


type Cow struct {}

func (c Cow) Eat() {
    animalData["cow"].Eat()
}

func (c Cow) Move() {
    animalData["cow"].Move()
}

func (c Cow) Speak() {
    animalData["cow"].Speak()
}


type Bird struct {}

func (b Bird) Eat() {
    animalData["bird"].Eat()
}

func (b Bird) Move() {
    animalData["bird"].Move()
}

func (b Bird) Speak() {
    animalData["bird"].Speak()
}


type Snake struct {}

func (s Snake) Eat() {
    animalData["snake"].Eat()
}

func (s Snake) Move() {
    animalData["snake"].Move()
}

func (s Snake) Speak() {
    animalData["snake"].Speak()
}


type CowBirdSnake struct {
    Food, Locomotion, Sound string
}

var animalData = map[string]CowBirdSnake{
    "cow": {"grass", "walk", "moo"},
    "bird": {"worms", "fly", "peep"},
    "snake": {"mice", "slither", "hsss"},
}

func (a CowBirdSnake) Eat() {
    fmt.Println(a.Food)
}

func (a CowBirdSnake) Move() {
    fmt.Println(a.Locomotion)
}

func (a CowBirdSnake) Speak() {
    fmt.Println(a.Sound)
}

func (a CowBirdSnake) Dispatch(s string) {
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
    var animals = make(map[string]Animal)
    for {
        fmt.Print("> ")
        var cmd string
        fmt.Scan(&cmd)
        switch cmd {
            case "newanimal":
                var name, animalType string
                fmt.Scan(&name, &animalType)
                var animal Animal
                switch animalType {
                    case "cow":
                        animal = Cow{}
                    case "bird":
                        animal = Bird{}
                    case "snake":
                        animal = Snake{}
                    default:
                        fmt.Println("Unknown animal type")
                        continue
                }
                animals[name] = animal
                fmt.Println("Created it!")
            case "query":
                var name, action string
                fmt.Scan(&name, &action)
                var animal = animals[name]
                switch action {
                    case "eat":
                        animal.Eat()
                    case "move":
                        animal.Move()
                    case "speak":
                        animal.Speak()
                }
            
        }
    }
}