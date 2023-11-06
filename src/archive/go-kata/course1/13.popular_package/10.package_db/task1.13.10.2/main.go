package main

import (
    _ "github.com/mattn/go-sqlite3"
    "database/sql"
    "github.com/Masterminds/squirrel"
)

type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
    Age  int    `json:"age"`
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

    _, err = db.Exec(`CREATE TABLE users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT,
        age INTEGER
    )`)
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

    // _, err = db.Exec("INSERT INTO users (id, name, age) VALUES (?, ?, ?)", user.ID, user.Name, user.Age)
    _, err = db.Exec("INSERT INTO users (name, age) VALUES (?, ?)", user.Name, user.Age)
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

    rows, err := db.Query("SELECT * FROM users WHERE id = ?", id)
    if err != nil{
        return User{}, err
    }
    defer rows.Close()

    var user User
    for rows.Next() {
        err = rows.Scan(&user.ID, &user.Name, &user.Age)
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

    _, err = db.Exec("UPDATE users SET name = ?, age = ? WHERE id = ?", user.Name, user.Age, user.ID)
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

    _, err = db.Exec("DELETE FROM users WHERE id = ?", id)
    if err != nil {
        return err
    }
    return nil
}

func PrepareQuery(operation string, table string, user User) (string, []interface{}, error) {
    switch operation {
        case "create":
            
    }
}