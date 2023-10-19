package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    testData := []struct{
        input []User
        must []User
    }{
        {
            []User{{"foo", 0, "bar"}, {"foo", 0, "bar"}},
            []User{{"foo", 0, "bar"}},
        },
        {
            []User{{"foo", 0, "bar"}, {"bar", 0, "bar"}, {"baz", 0, "bar"}},
            []User{{"foo", 0, "bar"}, {"bar", 0, "bar"}, {"baz", 0, "bar"}},
        },
    }
    for _, testCase := range testData {
        assert.Equal(t, testCase.must, getUniqueUsers(testCase.input))
    }
    
}