package main

import "fmt"

func main() {}

func getVariableType(variable interface{}) string {
    return fmt.Sprintf("%T", variable)
}