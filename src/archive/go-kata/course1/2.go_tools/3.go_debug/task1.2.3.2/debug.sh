#!/bin/bash
echo "Debug started..."
dlv debug $1
go build main.go -o myprogram
dlv exec myprogram
./myprogram
echo "Debug ended."