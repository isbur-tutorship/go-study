package main

import (
    "fmt"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/Masterminds/squirrel"
)

func Test(t *testing.T) {
    
    query, args, err := PrepareQuery("select", "test", User{ID: 1}).(squirrel.SelectBuilder).ToSql()
    assert.Equal(t, "SELECT test.id, test.name, test.age, test_comments.id, test_comments.text, test_comments.user_id FROM test JOIN test_comments ON test.id = test_comments.user_id WHERE test.id = ?", query)
    assert.Equal(t, 1, args[0])
    //fmt.Println(query, args, err)
    
    
    createTable("test")

    
    builder := PrepareQuery("insert", "test", User{Name: "johnsnow", Age: 30, Comments: []Comment{{Text: "hello", UserID: 1}}})
    ifErrPrint(
        execBuilder(builder))
    q, a, _ := builder.(squirrel.InsertBuilder).ToSql()
    assert.Equal(t, "INSERT INTO test (name,age) VALUES (?,?) ; INSERT INTO test_comments (text,user_id) VALUES (?,?)", q)
    assert.Equal(t, []any{"johnsnow", 30, "hello", 1}, a)
    //fmt.Println("InsertBuilder SQL:\n", q, a)
    
    //fmt.Println(execStringQuery(q, a))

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

    
    assert.Equal(t, "johnsnow", users[0].Name)
    fmt.Println(users, err)


    builder = PrepareQuery("delete", "test", User{ID: 1})
    q, a, _ = builder.(squirrel.DeleteBuilder).ToSql()
    fmt.Println("DELETE FROM test WHERE id = 1:\n", q, a)
    ifErrPrint(
        execBuilder(builder))

    users, err = queryBuilder(
        PrepareQuery("select", "test", User{ID: 1}))

    assert.Equal(t, 0, len(users))
    fmt.Println("SELECT * FROM test after DELETE stmt:\n", users, err)
    
    dropTable("test")
}