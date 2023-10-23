package main

type TVer interface{
    switchOFF()
    switchOn()
    GetStatus() bool
    GetModel() string
}


type SamsungTV struct{
    status bool
    model string
}

func (s *SamsungTV) switchOFF(){
    s.status = false
}

func (s *SamsungTV) switchOn() {
    s.status = true
}

func (s *SamsungTV) GetStatus() bool {
    return s.status
}

func (s *SamsungTV) GetModel() string {
    return s.model
}

func (s *SamsungTV) SamsungHub() {}


type LgTV struct{
    status bool
    model string
}

func (s *LgTV) switchOFF(){
    s.status = false
}

func (s *LgTV) switchOn() {
    s.status = true
}

func (s *LgTV) GetStatus() bool {
    return s.status
}

func (s *LgTV) GetModel() string {
    return s.model
}

func (s *LgTV) LGHub() {}


func main() {}

