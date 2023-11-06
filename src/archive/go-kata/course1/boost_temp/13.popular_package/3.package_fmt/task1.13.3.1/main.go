package main

import (
    "fmt"
    "strings"
)

func main() {}

func generateMathString(operands []int, operator string) string {
    if len(operands) == 0 || !strings.Contains("*/+-", operator) {
        return ""
    }
    result := operands[0]
    switch operator {
        case "+":
            for i := 1; i < len(operands); i++ {
                result += operands[i]
            }
        case "-":
            for i := 1; i < len(operands); i++ {
                result -= operands[i]
            }
        case "*":
            for i := 1; i < len(operands); i++ {
                result *= operands[i]
            }
        case "/":
            for i := 1; i < len(operands); i++ {
                result /= operands[i]
            }
    }
    s := fmt.Sprint(operands[0])
    for i := 1; i < len(operands); i++ {
        s += " " + operator + " " + fmt.Sprint(operands[i])
    }
    s += " = " + fmt.Sprint(result)
    return s
}