package main

import (
    "testing"
    "github.com/stretchr/testify/assert"
)

func Test(t *testing.T) {
    order := Order{}
    dish1 := Dish{Name: "Pizza", Price: 10.99}
    dish2 := Dish{Name: "Burger", Price: 5.99}
    
    order.AddDish(dish1)
    order.AddDish(dish2)
    
    order.CalculateTotal()
    assert.InDelta(t, 16.98, order.Total, 1e-3)
    
    order.RemoveDish(dish1)
    
    order.CalculateTotal()
    assert.InDelta(t, 5.99, order.Total, 1e-3)
}