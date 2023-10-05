package main

import "fmt"

func main() {
    fmt.Println(getFilePermissions(644))
}

func getFilePermissions(flag int) string {
    var a,b,c int
    a = flag / 100
    b = flag / 10 % 10
    c = flag % 10
    return "Owner:"+octToStr(a)+
            " Group:"+octToStr(b)+
            " Other:"+octToStr(c)
}

func octToStr(number int) string {
    var a,b,c string = "-", "-", "-"
    if number & 4 != 0 {
        a = "Read"
    }
    if number & 2 != 0 {
        b = "Write"
    }
    if number & 1 != 0 {
        c = "Execute"
    }
    return a + "," + b + "," + c
}