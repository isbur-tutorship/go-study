package main

import (
    "path/filepath"
    "os"
    "gopkg.in/yaml.v2"
)

func main() {}

func writeYAML(filePath string, data []User) error {
    output, err := yaml.Marshal(data)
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

type User struct {
    Name     string    `json:"name"`
    Age      int       `json:"age"`
    Comments []Comment `json:"comments"`
}

type Comment struct {
    Text string `json:"text"`
}
