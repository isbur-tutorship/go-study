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
    fmt.Print(`server:
  port: "8080"
db:
  host: "localhost"
  port: "5432"
  user: "admin"
  password: "password123"`)
}

func getYAML(data []Config) (string, error) {
    output, err := yaml.Marshal(data)
    return string(output), err
}