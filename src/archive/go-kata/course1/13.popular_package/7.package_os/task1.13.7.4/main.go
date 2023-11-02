package main

import (
    "fmt"
    "os/exec"
)

func main() {}

func ExecBin(binPath string, args ...string) string {

    cmd := exec.Command(binPath, args...)
   
    data, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Sprint(err)
    }
    
    return string(data)
}