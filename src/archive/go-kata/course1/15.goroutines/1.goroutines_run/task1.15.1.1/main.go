package main

import "time"

func main() {}


func NotifyOnTimer(timer *time.Timer, stop chan bool) <-chan string {
    answerch := make(chan string)
    var flag bool
    go func() {
        for {
            select {
                case flag = <-stop:
                    if flag {
                        answerch <- "Горутина завершила работу"
                    }
                case <-timer.C:
                    if flag {
                        answerch <- "Горутина завершила работу раньше, чем таймер сработал"
                    } else {
                        answerch <- "Горутина завершила работу позже, чем таймер сработал"
                    }
                    close(answerch)
                default:
            }
        }
    }
    return <-answerch
}
