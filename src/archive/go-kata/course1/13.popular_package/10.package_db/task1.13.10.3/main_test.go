package main

import (
    "fmt"
    "testing"
    _ "github.com/stretchr/testify/assert"
    "github.com/Masterminds/squirrel"
)

func Test(t *testing.T) {
    query, args, err := PrepareQuery("select", "test", User{ID: 1}).(squirrel.SelectBuilder).ToSql()
    fmt.Println(query, args, err)
}