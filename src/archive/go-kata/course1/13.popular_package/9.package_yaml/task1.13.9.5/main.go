package main

import (
    "errors"
    "fmt"
    "encoding/json"
    "gopkg.in/yaml.v2"
)

func main() {}

func unmarshal(data []byte, v interface{}) error {
    
    errYAML := yaml.Unmarshal(data, v)
    if errYAML == nil {
        return nil
    }
    errJSON := json.Unmarshal(data, v)
    if errJSON == nil {
        return nil
    }
    
    return errors.New(fmt.Sprint(errJSON, errYAML))
    
}