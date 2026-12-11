#!/bin/bash
do_not_copy=false
while getopts ":b:" option; do
    case "${option}" in
        b)    
            do_not_copy=true
            create_bash=true
            shift $((OPTIND-2))
            ;;
    esac
done
if [ -z "$1" ]; then
  echo "Usage: new <path>"
  exit 1
fi

mkdir -p $MYPATH/$1
# touch $MYPATH/$1/main.go
if [ "$do_not_copy" = false ]; then
    cat $PROJECT_ROOT/src/msc/main_template.go > $MYPATH/$1/main.go
    cat $PROJECT_ROOT/src/msc/main_test_template.go > $MYPATH/$1/main_test.go
fi
if [ "$create_bash" = true ]; then
    touch $MYPATH/$1/script.sh
    chmod +x $MYPATH/$1/script.sh
fi