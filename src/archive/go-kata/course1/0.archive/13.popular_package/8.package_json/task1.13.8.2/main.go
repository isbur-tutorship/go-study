package main

import "encoding/json"

type User struct {
    Name     string    `json:"name"`
    Age      int       `json:"age"`
    Comments []Comment `json:"comments"`
}

type Comment struct {
    Text string `json:"text"`
}

func main() {}

func getUsersFromJSON(data []byte) ([]User, error) {
    var users []User
    err := json.Unmarshal(data, &users)
    return users, err
}