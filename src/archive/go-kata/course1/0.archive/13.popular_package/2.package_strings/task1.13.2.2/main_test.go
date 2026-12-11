package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    users := []User{
        {
            Name: "Betty",
            Comments: []Comment{
                {Message: "good Comment 1"},
                {Message: "BaD CoMmEnT 2"},
                {Message: "Bad Comment 3"},
                {Message: "Use camelCase please"},
            },
        },
        {
            Name: "Jhon",
            Comments: []Comment{
                {Message: "Good Comment 1"},
                {Message: "Good Comment 2"},
                {Message: "Good Comment 3"},
                {Message: "Bad Comments 4"},
            },
        },
    }
    users = FilterComments(users)
    assert.Equal(t, 
                []Comment{
                    {Message: "good Comment 1"},
                    {Message: "Use camelCase please"},
                },
                users[0].Comments)
}