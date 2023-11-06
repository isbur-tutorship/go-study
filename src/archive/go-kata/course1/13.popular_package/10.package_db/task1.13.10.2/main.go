package main

import (
    "errors"
    "database/sql"
    _ "github.com/mattn/go-sqlite3"
    "github.com/Masterminds/squirrel"
)

type User struct {
    ID   int        `json:"id"`
    Username string `json:"username"`
    Email  string   `json:"email"`
}

func main() {}

func connectToDatabase()(*sql.DB, error) {
    return sql.Open("sqlite3", "users.db")
}

func CreateUserTable() error {
    db, err := connectToDatabase()
    if err != nil {
        return err
    }
    defer db.Close()

    query, _, _ := PrepareQuery("create", "users", User{})

    _, err = db.Exec(query)
    if err != nil {
        return err
    }

    return nil
}


func InsertUser(user User) error {
    db, err := connectToDatabase()
    if err != nil {
        return err
    }
    defer db.Close()

    query, args, _ := PrepareQuery("insert", "users", user)
    
    _, err = db.Exec(query, args...)
    if err != nil {
        return err
    }

    return nil
}


func SelectUser(id int) (User, error) {
    db, err := connectToDatabase()
    if err != nil {
        return User{}, err
    }
    defer db.Close()

    query, args, _ := PrepareQuery("select", "users", User{ID: id})
    
    rows, err := db.Query(query, args...)
    if err != nil{
        return User{}, err
    }
    defer rows.Close()

    var user User
    for rows.Next() {
        err = rows.Scan(&user.ID, &user.Username, &user.Email)
        return user, err
    }
    return user, err
}

func UpdateUser(user User) error {
    db, err := connectToDatabase()
    if err != nil {
        return err
    }
    defer db.Close()

    query, args, _ := PrepareQuery("update", "users", user)
    
    _, err = db.Exec(query, args...)
    if err != nil {
        return err
    }
    return nil
}

func DeleteUser(id int) error {
    db, err := connectToDatabase()
    if err != nil {
        return err
    }
    defer db.Close()

    query, args, _ := PrepareQuery("delete", "users", User{ID: id})
    
    _, err = db.Exec(query, args...)
    if err != nil {
        return err
    }
    return nil
}

func PrepareQuery(operation string, table string, user User) (string, []interface{}, error) {
    switch operation {
        case "create":
            return "CREATE TABLE " + table + " (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT, email TEXT)", nil, nil
        case "insert":
            return squirrel.Insert(table).
                Columns("username", "email").
                Values(user.Username, user.Email).
                ToSql()
        case "select":
            return squirrel.Select("*").
                From(table).
                Where(squirrel.Eq{"id": user.ID}).
                ToSql()
        case "update":
            return squirrel.Update(table).
                Set("username", user.Username).
                Set("email", user.Email).
                Where(squirrel.Eq{"id": user.ID}).
                ToSql()
        case "delete":
            return squirrel.Delete("table").
                Where(squirrel.Eq{"id": user.ID}).
                ToSql()
    }
    return "", nil, errors.New("Invalid operation")
}