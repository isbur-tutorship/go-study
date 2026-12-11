package main

import (
    "fmt"
    "github.com/brianvoe/gofakeit/v6"
)

type User struct {
    Name string
    Age uint8
}

func main() {}

func getUsers()[]User{
    r := []User{}
    for i := 0; i<10; i++ {
        r = append(r, User{
            gofakeit.Name(),
            uint8(gofakeit.Number(18, 60)),
        })
    }
    return r
}

func preparePrint(users []User)string{
    r := ""
    for _, user := range users{
        r += fmt.Sprintf(
            "Имя: %s, Возраст: %d\n", 
            user.Name, 
            user.Age,
        )
    }
    return r
}