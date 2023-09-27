package main

import "fmt"

type Person = struct {
    name string
    age uint8
    city string
}

func main() {
    var current Person
    
    fmt.Print("Введите ваше имя: ")
    fmt.Scanln(&current.name)
    fmt.Print("Введите ваш возраст: ")
    fmt.Scanln(&current.age)
    fmt.Print("Введите ваш город: ")
    fmt.Scanln(&current.city)

    fmt.Println("Имя:", current.name)
    fmt.Println("Возраст:", current.age)
    fmt.Println("Город:", current.city)
    
}

