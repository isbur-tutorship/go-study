package main

import (
    "fmt"
    "testing"
    _ "github.com/stretchr/testify/assert"
    "github.com/Masterminds/squirrel"
)

func Test(t *testing.T) {
    /*
    query, args, err := PrepareQuery("select", "test", User{ID: 1}).(squirrel.SelectBuilder).ToSql()
    fmt.Println(query, args, err)
    */
    
    createTable("test")

    
    builder := PrepareQuery("insert", "test", User{Name: "johnsnow", Age: 30, Comments: []Comment{{Text: "hello", UserID: 1}}})
    ifErrPrint(
        execBuilder(
            builder))
    q, a, _ := builder.(squirrel.InsertBuilder).ToSql()
    fmt.Println("InsertBuilder SQL:\n", q, a)
    
    fmt.Println(execStringQuery(q, a))

    builder = squirrel.Select("*").From("test")//.Suffix("JOIN test_comments ON test.id = test_comments.user_id")
    q, a, _ = builder.(squirrel.SelectBuilder).ToSql()
    fmt.Println(q, a)
    u, e := queryWrapper(q, a)
    fmt.Println(u, e)

    builder = squirrel.Select("*").From("test").Suffix("JOIN test_comments ON test.id = test_comments.user_id")
    users, err := queryBuilder(builder)
    fmt.Println("SELECT * FROM test JOIN test_comments:\n", users, err)
    
    users, err = queryBuilder(
        PrepareQuery("select", "test", User{ID: 1}))

    /*
    assert.Equal(t, "johnsnow", users[0].Name)
    fmt.Println(users, err)

    ifErrPrint(
        execBuilder(
            PrepareQuery("delete", "test", User{ID: 1})))

    users, err = queryBuilder(
        PrepareQuery("select", "test", User{ID: 1}))

    assert.Equal(t, 0, len(users))
    fmt.Println(users, err)
    */
    dropTable("test")
}