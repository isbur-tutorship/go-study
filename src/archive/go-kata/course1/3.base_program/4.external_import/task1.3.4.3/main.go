package main

import (
    "fmt"
    "github.com/icrowley/fake"
)

func main() {
    fmt.Print(GenerateFakeData())
}


// GenerateFakeData — функция, которая будет генерировать фейковые данные с помощью библиотеки github.com/icrowley/fake
func GenerateFakeData() string {
	return "Name: " + fake.FullName() + "\n" +
		"Address: " + fake.StreetAddress() + "\n" +
		"Phone: " + fake.Phone() + "\n" +
		"Email: " + fake.EmailAddress() + "\n"
}
