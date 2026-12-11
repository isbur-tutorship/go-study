export PATH="$PATH:$(go env GOPATH)/bin"

alias cmt="$MISCELLANEOUS/commit.sh" 
alias push="$MISCELLANEOUS/push.sh"

cmtp(){
    cmt "$1"
    push
}

alias new="$MISCELLANEOUS/new.sh"

newmod(){ 
    $MISCELLANEOUS/newmod.sh $@
}

alias bench="$MISCELLANEOUS/bench.sh"
alias build="$MISCELLANEOUS/build.sh"
alias cover="$MISCELLANEOUS/cover.sh"
alias debug="$MISCELLANEOUS/debug.sh"

goget(){
    old_pwd="$PWD"
    cd "$MYPATH"
    go get "$1"
    cd "$old_pwd"
}

ret(){
    cd "$PROJECT_ROOT"
}

alias run="$MISCELLANEOUS/run.sh"

tidy(){
    cd $MYPATH/"${1%/*}"
    go mod tidy
}

qcd(){
    cd $MYPATH/"${1%/*}"
}