package main

import (
    "path/filepath"
    "encoding/json"
    "os"
)

type User struct {
    Name     string    `json:"name"`
    Age      int       `json:"age"`
    Comments []Comment `json:"comments"`
}

type Comment struct {
    Text string `json:"text"`
}

func main() {}

func writeJSON(filePath string, data []User) error {
    output, err := json.Marshal(data)
    if err != nil {
        return err
    }
    dir, _ := filepath.Split(filePath)
    if dir != "" {
        err = os.MkdirAll(dir, 0755)
        if err != nil {
            return err
        }
    }
    
    return os.WriteFile(filePath, output, 0644)
}