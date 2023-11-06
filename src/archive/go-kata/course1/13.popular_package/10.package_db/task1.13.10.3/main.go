package main

import (
    "errors"
    "fmt"
    "database/sql"
    "github.com/Masterminds/squirrel"
)


type User struct {
    ID       int       `json:"id"`
    Name     string    `json:"name"`
    Age      int       `json:"age"`
    Comments []Comment `json:"comments"`
}

type Comment struct {
    ID     int    `json:"id"`
    Text   string `json:"text"`
    UserID int    `json:"user_id"`
}

func main() {}

func connectToDatabase()(*sql.DB, error) {
    return sql.Open("sqlite3", "users.db")
}

func execStringQuery(query string, args []interface{}) error {
    db, err := connectToDatabase()
    if err != nil {
        return err
    }
    defer db.Close()

    _, err = db.Exec(query, args...)

    return err
}

func execBuilder(b any) error {
    db, err := connectToDatabase()
    if err != nil {
        return err
    }
    defer db.Close()

    switch b.(type) {
        case squirrel.DeleteBuilder:
            _, err =  b.(squirrel.DeleteBuilder).RunWith(db).Query()
            return err
        case squirrel.UpdateBuilder:
            _, err =  b.(squirrel.UpdateBuilder).RunWith(db).Query()
            return err
        case squirrel.InsertBuilder:
            _, err =  b.(squirrel.InsertBuilder).RunWith(db).Query()
            return err
        default:
            return errors.New("Invalid builder")
    }
}

func queryBuilder(b any) (User, error) {
    db, err := connectToDatabase()
    if err != nil {
        return User{}, err
    }
    defer db.Close()

    var rows *sql.Rows
    switch b.(type) {
        case squirrel.SelectBuilder:
            rows, err =  b.(squirrel.SelectBuilder).RunWith(db).Query()
        default:
            return User{}, errors.New("Invalid builder")
    }
    defer rows.Close()

    var user User
    user.Comments = make([]Comment, 1, 1)
    rows.Scan(&user.ID, &user.Name, &user.Age, &user.Comments[0].ID, &user.Comments[0].Text, &user.Comments[0].UserID)
    for rows.Next() {
        var comment Comment
        err := rows.Scan(nil, nil, nil, &comment.ID, &comment.Text, &comment.UserID)
        if err != nil {
            return User{}, err
        }
        user.Comments = append(user.Comments, comment)
    }
    return user, nil
}

func createTable(table string) error {
    query := "CREATE TABLE IF NOT EXISTS " + table + " (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, age INTEGER)"
    err := execStringQuery(query, nil)
    if err != nil {
        return nil
    }
    query = "CREATE TABLE IF NOT EXISTS " + table + "_users (id INTEGER PRIMARY KEY AUTOINCREMENT, text TEXT, user_id INTEGER)"
    err = execStringQuery(query, nil)
    return err
}

func PrepareQuery(operation string, table string, user User) any {
    
    comments_table := table + "_comments"
    
    switch operation {
        case "insert":
            builder := squirrel.Insert(table).
                Columns("name", "age").
                Values(user.Name, user.Age)
            for _, comment := range user.Comments {
                q, a, _ := squirrel.Insert(comments_table).
                    Columns("text", "user_id").
                    Values(comment.Text, comment.UserID).
                    ToSql()
                builder.Suffix("; " + q, a...)
            }
            return builder
        case "select":
            return squirrel.Select(
                    table + ".id",
                    table + ".name",
                    table + ".age",
                    comments_table + ".id",
                    comments_table + ".text",
                    comments_table + ".user_id",
                ).
                From(table).
                Suffix("JOIN " + comments_table).
                Suffix("ON " + table + ".id = " + comments_table + ".user_id").
                Suffix("WHERE " + table + ".id = ?", user.ID)
        case "update":
            builder := squirrel.Update(table).
                Set("name", user.Name).
                Set("age", user.Age).
                Where(squirrel.Eq{"id": user.ID})
            for _, comment := range user.Comments {
                q, a, _ := squirrel.Update(comments_table).
                    Set("text", comment.Text).
                    Set("user_id", comment.UserID).
                    Where(squirrel.Eq{"id": comment.ID}).
                    ToSql()
                builder.Suffix("; " + q, a...)
            }
            return builder
        case "delete":
            builder := squirrel.Delete(table).
                Where(squirrel.Eq{"id": user.ID})
            for _, comment := range user.Comments {
                q, a, _ := squirrel.Delete(comments_table).
                    Where(squirrel.Eq{"id": comment.ID}).
                    ToSql()
                builder.Suffix(q, a...)
            }
            return builder
    }
    return nil
}

func ifErrPrint(err error) {
    if err != nil {
        fmt.Println(err)
    }
}

func CreateUserTable() {
    ifErrPrint(createTable("users"))
}

func InsertUser(user User) {
    ifErrPrint(execBuilder(PrepareQuery("insert", "users", user)))
}

func SelectUser(userID int) User {
    user, err := queryBuilder(PrepareQuery("select", "users", User{ID: userID}))
    ifErrPrint(err)
    return user
}

func UpdateUser(user User) {
    ifErrPrint(execBuilder(PrepareQuery("update", "users", user)))
}

func DeleteUser(userID int) {
    ifErrPrint(execBuilder(PrepareQuery("delete", "users", User{ID: userID})))
}