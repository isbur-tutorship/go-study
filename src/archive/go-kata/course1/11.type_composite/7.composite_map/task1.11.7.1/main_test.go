package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    text := "Lorem ipsum dolor sit amet consectetur adipiscing elit ipsum"
    occurrences := countWordOccurrences(text)
    must := map[string]int{
        "Lorem": 1,
        "ipsum": 2,
        "dolor": 1,
        "sit": 1,
        "amet": 1,
        "consectetur": 1,
        "adipiscing": 1,
        "elit": 1,
    }
    assert.Equal(t, must, occurrences)
}