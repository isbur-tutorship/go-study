package main

import "regexp"

func main() {}

func isValidEmail(email string) bool {
    re, _ := regexp.Compile(`^[\w\d-_\.]+@[\w\d-_\.]+$`)
    return re.MatchString(email)
}