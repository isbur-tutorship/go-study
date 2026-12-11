package main

import (
    "reflect"
)

func main() {}

func getType(i interface{}) string {
    switch v := i.(type) {
        case nil:
            return "Пустой интерфейс"
        default:
            return reflect.TypeOf(v).String()
    }
}