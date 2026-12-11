#!/bin/bash

if [[ $# -ne 2 ]]; then
    echo "$1"
    echo "Usage: newmod <path> <module_name>"
    exit 1
fi

mkdir -p "$MYPATH/$1"
# touch $MYPATH/$1/main.go
cat "$MISCELLANEOUS/main_template.go" > "$MYPATH/$1/main.go"
cat "$MISCELLANEOUS/main_test_template.go" > "$MYPATH/$1/main_test.go"
cd "$MYPATH/$1"
go mod init "$2"
go mod tidy
go work use .