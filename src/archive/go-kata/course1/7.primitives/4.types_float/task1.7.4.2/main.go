package main

import (
    "github.com/mattevans/dinero"
    "fmt"
    "time"
)

func main() {
    fmt.Println(currencyPairRate("USD", "EUR", 100.0))
}


func currencyPairRate(from, to string, amount float64) float64 {
    client := dinero.NewClient(
        "f50680b2a7304a8288a2244f8fbae4a8",
        from,
        20*time.Minute,
    )
    ratePtr, _ := client.Rates.Get(to)
    return amount * (*ratePtr)
}