package main

import (
	"fmt"
    "reflect"
    "go/types"
)

func main() {
	A := []int{1,2,3,4,5}
    _ = A
    r := reflect.TypeOf(main)
    fmt.Println(r)
    fmt.Println(reflect.TypeOf(r))
    fmt.Println(r.Kind())
    fmt.Println(r.NumOut())
    fmt.Println(make([]int,3,5))
    // How to make this line work?
    //fmt.Println(*v)
}

func test(a types.Type) {
    fmt.Println(a)
}
