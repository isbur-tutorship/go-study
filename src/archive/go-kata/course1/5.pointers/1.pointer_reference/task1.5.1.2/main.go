package main

import "fmt"

func main(){
    fmt.Println(int(5/2), 5/2)
}

// mutate будет изменять значение переменной a на 42
func mutate(a *int) {
    *a = 42
}

// ReverseString будет изменять порядок символов в строке на обратный.
func ReverseString(str *string) {
    var n int = len(*str)
    for i := 0; i < int(n / 2); i++ {
        
    }
}