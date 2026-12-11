package main

import (
    "fmt"
    "testing"
    _ "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    // Пример использования интерфейсов
    var cell Cell = &AnimalCat{
        AnimalEukaryote{
            &AnimalCell{},
        },
    }
    cell.Grow()
    newCell := cell.Divide()
    fmt.Println(newCell)

    var nonCell NonCellular = &InfluenzaVirus{}
    nonCell.Infect()
    newNonCell := nonCell.Replicate()
    fmt.Println(newNonCell)
}