package main

import "time"

func main() {}

func NotifyEvery(ticker *time.Ticker, d time.Duration, message string) <-chan string {
    timer := time.NewTimer(d)
    answerch := make(chan string)
    go func() {
        for {
            <-ticker.C
            answerch <- message
        }
    }()
    go func() {
        <-timer.C
        ticker.Stop()
        close(answerch)
    }()
    return answerch
}