package main

import "strings"

func main() {}

type User struct {
    Name     string
    Comments []Comment
}

type Comment struct {
    Message string
}

func FilterComments(users []User) []User {
    for i, user := range users {
        comments := make([]Comment, 0)
        for _, comment := range user.Comments {
            if !IsBadComment(comment.Message) {
                comments = append(
                    comments, 
                    comment,
                )
            }
        }
        users[i].Comments = comments
    }
    
    return users
}

func IsBadComment(comment string) bool {
    return strings.Contains(strings.ToLower(comment), "bad")
}

func GetBadComments(users []User) []Comment {
    badComments := make([]Comment, 0)
    for _, user := range users {
        for _, comment := range user.Comments {
            if IsBadComment(comment.Message) {
                badComments = append(badComments, comment)
            }
        }
    }
    return badComments
}

func GetGoodComments(users []User) []Comment {
    goodComments := make([]Comment, 0)
    for _, user := range users {
        for _, comment := range user.Comments {
            if !IsBadComment(comment.Message) {
                goodComments = append(goodComments, comment)
            }
        }
    }
    return goodComments
}