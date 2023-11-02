package main

import (
    "os/exec"
)

func main() {}

func ExecBin(binPath string, args ...string) string {

    cmd := exec.Command(binPath, args...)
   
    data, err := cmd.CombinedOutput()
    if err != nil {
        panic(err)
    }
    
    return string(data)
}