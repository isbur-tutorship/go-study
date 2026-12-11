package main

import (
    "errors"
    "fmt"
    "database/sql"
    _ "github.com/mattn/go-sqlite3"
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
        err = rows.Scan(&user.ID, &user.Name, &user.Age)
        if err != nil {
            return nil, err
        }
        users = append(users, user)
    }
    return users, nil
}

func execBuilder(b any) error {
    db, err := connectToDatabase()
    if err != nil {
        return err
    }
    defer db.Close()

    switch b.(type) {
        case squirrel.DeleteBuilder:
            _, err =  b.(squirrel.DeleteBuilder).RunWith(db).Exec()
            return err
        case squirrel.UpdateBuilder:
            _, err =  b.(squirrel.UpdateBuilder).RunWith(db).Exec()
            return err
        case squirrel.InsertBuilder:
            _, err =  b.(squirrel.InsertBuilder).RunWith(db).Exec()
            return err
        default:
            return errors.New("Invalid builder")
    }
}

func queryBuilder(b any) ([]User, error) {
    db, err := connectToDatabase()
    if err != nil {
        return nil, err
    }
    defer db.Close()

    var rows *sql.Rows
    switch b.(type) {
        case squirrel.SelectBuilder:
            rows, err =  b.(squirrel.SelectBuilder).RunWith(db).Query()
            if err != nil {
                return nil, err
            }
        default:
            return nil, errors.New("Invalid builder")
    }
    defer rows.Close()

    users := make([]User, 0, 1)
    var prev_user User
    var comment Comment
    rows.Next()
    rows.Scan(
        &prev_user.ID,
        &prev_user.Name,
        &prev_user.Age,
        &comment.ID,
        &comment.Text,
        &comment.UserID,
    )
    prev_user.Comments = make([]Comment, 0)
    if comment.ID != 0 {
        prev_user.Comments = append(prev_user.Comments, comment)
    }
    for rows.Next() {
        var cur_user User
        var comment Comment
        err := rows.Scan(&cur_user.ID, &cur_user.Name, &cur_user.Age, &comment.ID, &comment.Text, &comment.UserID)
        if err != nil {
            return nil, err
        }
        if cur_user.ID != prev_user.ID {
            fmt.Println("### REACHED CONDITION:\n", cur_user, prev_user)
            users = append(users, prev_user)
            prev_user = cur_user
            prev_user.Comments = make([]Comment, 0, 1)
        } 
        prev_user.Comments = append(prev_user.Comments, comment)
    }
    users = append(users, prev_user)
    if users[0].ID == 0 {
        return nil, nil
    }
    return users, nil
}

func createTable(table string) error {
    query := "CREATE TABLE IF NOT EXISTS " + table + " (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, age INTEGER)"
    err := execStringQuery(query, nil)
    if err != nil {
        return nil
    }
    query = "CREATE TABLE IF NOT EXISTS " + table + "_comments (id INTEGER PRIMARY KEY AUTOINCREMENT, text TEXT, user_id INTEGER)"
    err = execStringQuery(query, nil)
    return err
}

func dropTable(table string) error {
    query := "DROP TABLE " + table + "; DROP TABLE " + table + "_comments;"
    return execStringQuery(query, nil)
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
                builder = builder.Suffix("; " + q, a...)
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
                builder = builder.Suffix("; " + q, a...)
            }
            return builder
        case "delete":
            builder := squirrel.Delete(table).
                Where(squirrel.Eq{"id": user.ID})
            /*
            for _, comment := range user.Comments {
                q, a, _ := squirrel.Delete(comments_table).
                    Where(squirrel.Eq{"id": comment.ID}).
                    ToSql()
                builder = builder.Suffix(q, a...)
            }
            */
            return builder
    }
    return nil
}

func ifErrPrint(err error) {
    if err != nil {
        fmt.Println(err)
    }
}

func CreateUserTable() error {
    return createTable("users")
}

func InsertUser(user User) error {
    return execBuilder(PrepareQuery("insert", "users", user))
}

func SelectUser(userID int) (User, error) {
    users, err := queryBuilder(PrepareQuery("select", "users", User{ID: userID}))
    if err != nil{
        return User{}, err
    }
    if len(users) == 0 {
        return User{}, errors.New(fmt.Sprintf("user with id %d not found", userID))
    }
    return users[0], nil
}

func UpdateUser(user User) error {
    return execBuilder(PrepareQuery("update", "users", user))
}

func DeleteUser(userID int) error {
    return execBuilder(PrepareQuery("delete", "users", User{ID: userID}))
}