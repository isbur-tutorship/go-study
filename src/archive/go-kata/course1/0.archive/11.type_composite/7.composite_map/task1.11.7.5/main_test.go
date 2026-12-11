package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    sentence := "Lorem ipsum dolor sit amet consectetur adipiscing elit ipsum"
    filter := map[string]bool{"ipsum": true, "elit": true}
    
    filteredSentence := filterSentence(sentence, filter)
    assert.Equal(t, "Lorem dolor sit amet consectetur adipiscing", filteredSentence)
}