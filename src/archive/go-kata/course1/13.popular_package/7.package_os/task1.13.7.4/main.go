package main

import (
    "io"
    "os"
)

func main() {}

func ExecBin(binPath string, args ...string) string {
    old := os.Stdin
    r, _, err := os.Pipe()
    if err != nil {
        return ""
    }
    os.Stdin = r
    
    proc, err := os.StartProcess(binPath, append([]string{binPath}, args...), &os.ProcAttr{})
    if err != nil {
        return ""
    }
    _, err = proc.Wait()
    if err != nil {
        return ""
    }

    data, err := io.ReadAll(r)
    if err != nil {
        return ""
    }
    r.Close()
    os.Stdin = old
    return string(data)
    
}