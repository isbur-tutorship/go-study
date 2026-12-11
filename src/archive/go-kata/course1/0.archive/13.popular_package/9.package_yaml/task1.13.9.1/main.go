package main

import (
    "fmt"
    "gopkg.in/yaml.v2"
)

type Config struct {
    Server Server `yaml:"server"`
    Db     Db     `yaml:"db"`
}

type Server struct {
    Port string `yaml:"port"`
}

type Db struct {
    Host     string `yaml:"host"`
    Port     string `yaml:"port"`
    User     string `yaml:"user"`
    Password string `yaml:"password"`
}

func main() {
    configs := []Config{
        {
            Server{"8080"},
            Db{"localhost", "5432", "admin", "password123"},
        },
    }
    out, _ := getYAML(configs)
    fmt.Println(out)
}

func getYAML(data []Config) (string, error) {
    output, err := yaml.Marshal(data)
    return string(output), err
}