package main

import (
    "fmt"
    "math/rand"
    "sync"
    "time"
)

type Order struct {
    ID       int
    Complete bool
}

var orders []*Order
var completeOrders map[int]bool
var wg sync.WaitGroup
var processTimes chan time.Duration
var sinceProgramStarted time.Duration
var count int
var limitCount int

func main() {
    count = 30
    limitCount = 5
    processTimes = make(chan time.Duration, count)
    orders = GenerateOrders(count)
    completeOrders = GenerateCompleteOrders(count)
    programStart := time.Now()
    LimitSpawnOrderProcessing(limitCount)

    wg.Wait()
    sinceProgramStarted = time.Since(programStart)
    go func() {
        time.Sleep(1 * time.Second)
        close(processTimes)
    }()
    checkTimeDifference(limitCount)
}

func checkTimeDifference(limitCount int) {
    // do not edit
    var averageTime time.Duration
    var orderProcessTotalTime time.Duration
    var orderProcessedCount int
    for v := range processTimes {
        orderProcessedCount++
        orderProcessTotalTime += v
    }
    if orderProcessedCount != count {
        panic("orderProcessedCount != count")
    }
    averageTime = orderProcessTotalTime / time.Duration(orderProcessedCount)
    println("orderProcessTotalTime", orderProcessTotalTime/time.Second)
    println("averageTime", averageTime/time.Second)
    println("sinceProgramStarted", sinceProgramStarted/time.Second)
    println("sinceProgramStarted average", sinceProgramStarted/(time.Duration(orderProcessedCount)*time.Second))
    println("orderProcessTotalTime - sinceProgramStarted", (orderProcessTotalTime-sinceProgramStarted)/time.Second)
    if (orderProcessTotalTime/time.Duration(limitCount)-sinceProgramStarted)/time.Second > 0 {
        panic("(orderProcessTotalTime-sinceProgramStarted)/time.Second > 0")
    }
}

func LimitSpawnOrderProcessing(limitCount int) {
    limit := make(chan struct{}, limitCount)
    var t time.Time
    // limit spawn OrderProcessing worker by variable limit
    for _, order := range orders{
        go func(order *Order) {
            wg.Add(1)
            limit <- struct{}{}
            t = time.Now()
            OrderProcessing(order, limit, t)
        }(order)
    }
}

func OrderProcessing(order *Order, limit chan struct{}, t time.Time) {
    // complete orders if they completed
    time.Sleep(1 * time.Second)
    if completeOrders[order.ID] {
        order.Complete = true
    }
    processTimes <- time.Since(t)
    wg.Done()
    <- limit
}

func GenerateOrders(count int) []*Order {
    // generate uncomplete orders by count variable
    orders := make([]*Order, count)
    for i := 0; i < count; i++ {
        orders[i] = &Order{i, false}
    }
    return orders
}

func GenerateCompleteOrders(maxOrderID int) map[int]bool {
    // chance 50% to generate map of complete order
    completeOrders := make(map[int]bool, maxOrderID)
    for i := 0; i < maxOrderID + 1; i++ {
        completeOrders[i] = rand.Intn(2) == 0
    }
    return completeOrders
}