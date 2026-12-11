package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    assert.Equal(t, "bar foo baz", createUniqueText("bar bar bar foo foo baz"))
}