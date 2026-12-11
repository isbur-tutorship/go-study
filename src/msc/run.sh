#!/bin/bash
if [ -z "$1" ]; then
  echo "Usage: run <path-to-main.go>"
  exit 1
fi
cd "$MYPATH"/"${1%/*}"
go vet ./main.go
go test -bench=. --cover
go run ./main.go