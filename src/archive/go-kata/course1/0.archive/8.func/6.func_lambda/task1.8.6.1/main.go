package main

import "fmt"

func Sum(a ...int) int {
    var s int = 0
	for i := 0; i < len(a); i++ {
        s += a[i]
    }
    return s
}

func Mul(a ...int) int {
	var p int = 1
	for i := 0; i < len(a); i++ {
        p *= a[i]
    }
    return p
}

func Sub(a ...int) int {
    if len(a) == 0 {
        return 0
    }
	var s int = a[0]
	for i := 1; i < len(a); i++ {
        s -= a[i]
    }
    return s
}

func MathOperate(op func(a ...int) int, a ...int) int {
	return op(a...)
}

func main() {
	fmt.Println(MathOperate(Sum, 1, 1, 3))  // Output: 5
	fmt.Println(MathOperate(Mul, 1, 7, 3))  // Output: 21
	fmt.Println(MathOperate(Sub, 13, 2, 3)) // Output: 8
}