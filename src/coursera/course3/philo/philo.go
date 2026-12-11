package main

import (
    "fmt"
    "sync"
    "time"
)

type ChopS struct{sync.Mutex}

type Philo struct {
    leftCS, rightCS *ChopS
    number int
}

func (p *Philo) eat(limit chan struct{}) {
    var wg sync.WaitGroup
    wg.Add(2)
    go func() {
        p.leftCS.Lock()
        wg.Done()
    }()
    go func() {
        p.rightCS.Lock()
        wg.Done()
    }()
    wg.Wait()
    fmt.Println("starting to eat", p.number)
    time.Sleep(time.Millisecond * 1000)
    fmt.Println("finishing eating", p.number)
    wg.Add(2)
    go func() {
        p.leftCS.Unlock()
        wg.Done()
    }()
    go func() {
        p.rightCS.Unlock()
        wg.Done()
    }()
    wg.Wait()
    <- limit
}


func host() {
    CSticks := make([]*ChopS, 5)
    for i := 0; i < 5; i++ {
        CSticks[i] = new(ChopS)
    }
    var wg sync.WaitGroup
    limit := make(chan struct{}, 2)
    for i := 0; i < 5; i++ {
        wg.Add(3)
        philo := Philo{CSticks[i], CSticks[(i+1)%5], i}
        go func(p *Philo) {
            for i := 0; i < 3; i++ {
                limit <- struct{}{}
                p.eat(limit)
                wg.Done()
            }
        }(&philo)
    }
    wg.Wait()
}


func main() {
    host()
}