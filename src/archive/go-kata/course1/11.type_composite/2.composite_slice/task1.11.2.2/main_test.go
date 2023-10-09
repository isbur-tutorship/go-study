package main

import (
    "runtime"
    "testing"
    _ "github.com/stretchr/testify/assert"
)

func TestTest(t *testing.T) {
    t.Error(runtime.Version())
}