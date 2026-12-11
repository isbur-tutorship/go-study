#!/bin/bash
if [ -z "$1" ]; then
  echo "Usage: new <path-to-main.go>"
  exit 1
fi
cd $MYPATH
OUTPUT_FILE_NAME="${1%.*}"
go build -gcflags="all=-N -l" -o "$OUTPUT_FILE_NAME" $1