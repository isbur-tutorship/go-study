package main

import "fmt"

func main(){
    a := "abc"
    ReverseString(&a)
    fmt.Println(a)
}

// mutate будет изменять значение переменной a на 42
func mutate(a *int) {
    *a = 42
}

// ReverseString будет изменять порядок символов в строке на обратный.
func ReverseString(str *string) {
    var n int = len(*str)
    var newStr string
    for i := 0; i < n; i++ {
        newStr += string((*str)[n-i-1])
    }
    *str = newStr
}