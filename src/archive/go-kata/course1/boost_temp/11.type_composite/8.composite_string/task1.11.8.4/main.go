package main

func main() {}

func concatStrings(xs ...string) string {
    s := ""
    for _, x := range xs {
        s += x
    }
    return s
}