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

func main() {}

func getYAML(data []Config) string {
    output, err := yaml.Marshal(data)
    if err != nil {
        return fmt.Sprint(err)
    } else {
        return string(output)
    }
}