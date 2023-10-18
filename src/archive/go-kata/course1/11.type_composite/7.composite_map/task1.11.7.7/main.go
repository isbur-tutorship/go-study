package main

import "fmt"

type User struct {
    Nickname string
    Age      int
    Email    string
}

func main() {}

func getUniqueUsers(users []User) []User {
    uniqueUsers := make(map[string]*User, len(users))
    for _, user := range users {
        if _, ok := uniqueUsers[user.Nickname]; !ok {
            uniqueUsers[user.Nickname] = &user
        }
    }
    answer := make([]User, len(uniqueUsers), len(uniqueUsers))
    n := 0
    for _, user := range users {
        if userPtr, ok := uniqueUsers[user.Nickname]; ok {
            answer[n] = *userPtr
            delete(uniqueUsers, user.Nickname)
            n++
        }
    }
    return answer
}