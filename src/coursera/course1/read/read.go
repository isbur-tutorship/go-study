package main

import (
    "bufio"
    "fmt"
    "io"
    "log"
    "os"
    "strings"
)

type Name struct {
    fname string
    lname string
}

func main() {
    r := bufio.NewReader(os.Stdin)
    fmt.Println("Enter file name:")
    filename, _ := r.ReadString('\n')
    filename = strings.TrimSpace(filename)

    file, err := os.Open(filename)
    if err != nil {
        log.Fatal(err)
    }
    r = bufio.NewReader(file)
    
    var names []Name
    s, err := r.ReadString('\n')
    if err != nil {
        log.Fatal(err)
    }
    for ; err == nil; s, err = r.ReadString('\n') {
        names = append(names, parseName(s))
    }
    if err == io.EOF {
        names = append(names, parseName(s))
    }

    fmt.Println("Names list:")
    for _, name := range names {
        fmt.Printf("f:%s l:%s\n", name.fname, name.lname)
    }
}


func parseName(s string) Name {
    var name Name
    var curStringSlice []string
    s = strings.TrimSpace(s)
    curStringSlice = strings.Split(s, " ")
    name.fname = curStringSlice[0]
    name.lname = curStringSlice[1]
    return name
}