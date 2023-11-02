package main

import (
    "errors"
    "fmt"
    "encoding/json"
    "gopkg.in/yaml.v2"
)

func main() {}

func unmarshal(data []byte, v interface{}) error {
    errJSON := json.Unmarshal(data, v)
    if errJSON == nil {
        return nil
    }
    errYAML := yaml.Unmarshal(data, v)
    if errYAML == nil {
        return nil
    }
    
    return errors.New(fmt.Sprint(errJSON, errYAML))
    
}