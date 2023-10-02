package main

import (
	"bytes"
	"fmt"
	"text/template"
)

func main() {
    fmt.Println(UserInfo("John", "Washington", "+7000-000-00-00", 0, 0))
}

func UserInfo (name, city, phone string, age, weight int) string {
    type UserInfo = struct {
        Name, City, Phone string
        Age, Weight int
    }
    UserInfoStruct := UserInfo{name, city, phone, age, weight}
    UserInfoTemplate, err := template.New("UserInfo").Parse(
    "Имя: {{.Name}}, Город: {{.City}}, Телефон: {{.Phone}}{{if .Age}}, Возраст: {{.Age}}{{end}}{{if .Weight}}, Вес: {{.Weight}}{{end}}",
    )
    if err != nil {
        fmt.Println("YOU BITCH GIMME VALID TEMPLATE")
        return ""
    }
    var TempBuffer bytes.Buffer
    UserInfoTemplate.Execute(&TempBuffer, UserInfoStruct)
    return TempBuffer.String()
}