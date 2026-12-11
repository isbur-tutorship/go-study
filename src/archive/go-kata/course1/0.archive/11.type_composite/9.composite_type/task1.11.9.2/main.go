package main

type TVer interface{
    switchOFF() bool
    switchOn() bool
    GetStatus() bool
    GetModel() string
}


type SamsungTV struct{
    status bool
    model string
}

func (s *SamsungTV) switchOFF() bool {
    s.status = false
    return true
}

func (s *SamsungTV) switchOn() bool {
    s.status = true
    return true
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

func (s *LgTV) switchOFF() bool {
    s.status = false
    return true
}

func (s *LgTV) switchOn() bool {
    s.status = true
    return true
}

func (s *LgTV) GetStatus() bool {
    return s.status
}

func (s *LgTV) GetModel() string {
    return s.model
}

func (s *LgTV) LGHub() {}


func main() {}

