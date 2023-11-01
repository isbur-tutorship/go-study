package main

import (
    . "go-kata/course1/13.popular_package/1.package_collection/task1.13.1.1/collection"
)

/*
//go:generate grizzly generate main.go
//grizzly:generate
type User struct {
    Id   int
    Name string
    Age  int
}
*/
func main(){}

func getUsersByCondition(users []*User, condition string) []*User {
    newUsers := NewUserCollection(users)

    conditions := map[string]func(*User) bool{
        "age > 18": func(user *User) bool { return user.Age > 18 },
        "age < 18": func(user *User) bool { return user.Age < 18 },
        "age >= 18": func(user *User) bool { return user.Age >= 18 },
        "age <= 18": func(user *User) bool { return user.Age <= 18 },
        "age = 18": func(user *User) bool { return user.Age == 18 },
    }

    return newUsers.Filter(conditions[condition]).Items
}

func getUsersByAge(users []*User, age int) []*User {
    newUsers := NewUserCollection(users)
    return newUsers.Filter(func(user *User) bool { return user.Age == age }).Items
}

func getUsersByNickName(users []*User, nickName string) []*User {
    newUsers := NewUserCollection(users)
    return newUsers.Filter(func(user *User) bool { return user.Name == nickName }).Items
}

func getUsersUniqueNickName(users []*User) []*User {
    newUsers := NewUserCollection(users)
    return newUsers.UniqByName().Items
}