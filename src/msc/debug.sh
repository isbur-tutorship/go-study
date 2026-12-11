#!/bin/bash
if [ -z "$1" ]; then
  echo "Usage: new <path-to-main.go>"
  exit 1
fi
cd $MYPATH/"${1%/*}"
#go build -gcflags="all=-N -l" ./main.go
#./main
yaegi -i ./main.go
# Ctrl+D to exit