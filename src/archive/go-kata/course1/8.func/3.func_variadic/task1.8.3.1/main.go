package main

import (
    "fmt"
    "strings"
)

func main() {
    fmt.Println(UserInfo("John", 42))
}

func UserInfo(name string, age int, cities ...string) string {
    return fmt.Sprint(
        "Имя: ", name,
        ", возраст: ", age,
        ", города: ", strings.Join(cities, ", "),
    )
}