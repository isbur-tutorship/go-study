#!/bin/bash
echo "Compiling started…" #… - Опасность раз!
go build main.go
echo "Compiling complete"
chmod +x ./main
echo "Trying to launch program"
./main
echo "Program exited."

