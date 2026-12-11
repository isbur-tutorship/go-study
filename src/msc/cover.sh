#!/bin/bash
if [ -z "$1" ]; then
  echo "Usage: run <path-to-main.go>"
  exit 1
fi
cd $MYPATH/"${1%/*}"
go test -coverprofile=cover.out
go tool cover -html=cover.out -o coverage.html