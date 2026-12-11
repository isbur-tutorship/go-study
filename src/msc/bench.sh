#!/bin/bash
if [ -z "$1" ]; then
  echo "Usage: bench <path-to-main.go>"
  exit 1
fi
cd $MYPATH/"${1%/*}"
go test -cpuprofile=cpu.prof -memprofile=mem.prof -bench=. -benchmem
go tool pprof -http=0.0.0.0:8080 cpu.prof
go tool pprof -http=0.0.0.0:8080 mem.prof
