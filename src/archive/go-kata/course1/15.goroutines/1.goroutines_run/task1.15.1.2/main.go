package main

import (
    "fmt"
    "time"
)

func main() {
    ticker := time.NewTicker(1 * time.Second)

    data := NotifyEvery(ticker, 5*time.Second + 50 * time.Millisecond, "Таймер сработал")

    for v := range data {
        fmt.Println(v)
    }

    fmt.Println("Программа завершена")
}

func NotifyEvery(ticker *time.Ticker, d time.Duration, message string) <-chan string {
    timer := time.NewTimer(d)
    answerch := make(chan string)

    go func() {
        for {
            select {
                case <-ticker.C:
                    answerch <- message
                case <-timer.C:
                    //answerch <- message
                    ticker.Stop()
                    close(answerch)
                default:
            }
        }
    }()
    /*
    go func() {
        for {
            <-ticker.C
            answerch <- message
        }
    }()
    go func() {
        <-timer.C
        ticker.Stop()
        answerch <- message
        close(answerch)
    }()
    */
    return answerch
}