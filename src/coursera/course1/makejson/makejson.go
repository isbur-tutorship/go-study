package main

import (
    "bufio"
	"encoding/json"
	"fmt"
    "os"
    "strings"
)

func main() {
    r := bufio.NewReader(os.Stdin)
    fmt.Println("Enter a name:")
    name, _ := r.ReadString('\n')
    name = strings.TrimSpace(name)
    fmt.Println("Enter an address:")
    var address string
    address, _ = r.ReadString('\n')
    address = strings.TrimSpace(address)
    answer_map := map[string]string{"name": name, "address": address}
    answer_json, _ := json.Marshal(answer_map)
    fmt.Println(string(answer_json))
}