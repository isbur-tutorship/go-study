package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	var storageString string
	fmt.Println("Enter a string:")
	storageString, _ = reader.ReadString('\n')
	storageString = strings.TrimSpace(strings.ToLower(storageString))

	if strings.HasPrefix(storageString, "i") &&
		strings.Index(storageString, "a") != -1 &&
		strings.HasSuffix(storageString, "n") {
		fmt.Println("Found!")
	} else {
		fmt.Println("Not Found!")
	}
}
