package main

import (
    "fmt"
    "testing"
    "github.com/stretchr/testify/assert"
    _ "github.com/Masterminds/squirrel"
)

func Test(t *testing.T) {
    query, _, _ := PrepareQuery("create", "test", User{})
    execWrapper(query, nil)

    query, args, _ := PrepareQuery("insert", "test", User{Username: "johnsnow", Email: "johnsnow@gmail.com"})
    execWrapper(query, args)

    query, args, _ = PrepareQuery("select", "test", User{ID: 1})
    //query, args, _ = squirrel.Select("*").From("test").ToSql()
    users, _ := queryWrapper(query, args)
    
    assert.Equal(t, 1, len(users))
    fmt.Println(users)

    query, args, _ = PrepareQuery("delete", "test", User{ID: 1})
    execWrapper(query, args)

    query, args, _ = PrepareQuery("select", "test", User{ID: 1})
    users, _ = queryWrapper(query, args)
    assert.Equal(t, 0, len(users))
    fmt.Println(users)

    dropTable("test")
}