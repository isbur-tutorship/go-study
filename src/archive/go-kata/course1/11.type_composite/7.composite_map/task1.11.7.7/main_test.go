package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    assert.Equal(t, 
                 []User{{"foo", 0, "bar"}}, 
                 getUniqueUsers([]User{{"foo", 0, "bar"}, {"foo", 0, "bar"}}),
    )
}