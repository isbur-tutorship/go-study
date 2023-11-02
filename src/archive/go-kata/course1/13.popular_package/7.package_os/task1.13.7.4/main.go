package main

import (
    "fmt"
    "os/exec"
)

func main() {}

func ExecBin(binPath string, args ...string) string {

    _, err := exec.LookPath(binPath)
    if err != nil {
        return fmt.Sprint(err)
    }
    
    cmd := exec.Command(binPath, args...)
   
    data, err := cmd.CombinedOutput()
    if err != nil {
        panic(err)
    }
    
    return string(data)
}