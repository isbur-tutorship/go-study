package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
)

func main() {
    reader := bufio.NewReader(os.Stdin)
    s, _ := reader.ReadString('\n')
    for i := 0; i < len(s); i++ {
        fmt.Println(strconv.FormatUint(uint64(s[i]), 2))
    }
}