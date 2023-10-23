package main

type TVer interface{
    switchOFF(TVer)
    switchOn(TVer)
    GetStatus() bool
    GetModel() string
}


type SamsungTV struct{
    status bool
    model string
}

func (s *SamsungTV) switchOFF(tv TVer){
}


func main() {}

