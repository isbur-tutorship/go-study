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

func execWrapper(query string, args []interface{}) error {
    db, err := connectToDatabase()
    if err != nil {
        return err
    }
    defer db.Close()

    _, err = db.Exec(query, args...)
    
    return err
}

func queryWrapper(query string, args []interface{}) ([]User, error) {
    db, err := connectToDatabase()
    if err != nil {
        return nil, err
    }
    defer db.Close()

    rows, err := db.Query(query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    users := make([]User, 0)
    for rows.Next() {
        var user User
        err = rows.Scan(&user.ID, &user.Username, &user.Email)
        if err != nil {
            return nil, err
        }
        users = append(users, user)
    }
    return users, nil
}

func CreateUserTable() error {
    query, _, _ := PrepareQuery("create", "users", User{})
    return execWrapper(query, nil)
}

func dropTable(table string) error {
    query := "DROP TABLE " + table + ";"
    return execWrapper(query, nil)
}

func InsertUser(user User) error {
    query, args, _ := PrepareQuery("insert", "users", user)
    return execWrapper(query, args)
}

func SelectUser(id int) (User, error) {
    query, args, _ := PrepareQuery("select", "users", User{ID: id})
    users, err := queryWrapper(query, args)
    if err != nil {
        return User{}, err
    }
    if len(users) == 0 {
        return User{}, errors.New("user not found")
    }
    return users[0], nil
}

func UpdateUser(user User) error {
    query, args, _ := PrepareQuery("update", "users", user)
    return execWrapper(query, args)
}

func DeleteUser(id int) error {
    query, args, _ := PrepareQuery("delete", "users", User{ID: id})
    return execWrapper(query, args)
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
            return squirrel.Delete(table).
                Where(squirrel.Eq{"id": user.ID}).
                ToSql()
    }
    return "", nil, errors.New("Invalid operation")
}