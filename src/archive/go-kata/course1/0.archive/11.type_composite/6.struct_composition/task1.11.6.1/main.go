package main

func main() {}

type Dish struct {
    Name  string
    Price float64
}

type Order struct {
    Dishes []Dish
    Total  float64
}

func (order *Order) AddDish(dish Dish) {
    (*order).Dishes = append((*order).Dishes, dish)
}

func (order *Order) RemoveDish(dish Dish) {
    dishes := &((*order).Dishes)
    for i, curdish := range *dishes {
        if curdish.Name == dish.Name {
            (*dishes)[i] = (*dishes)[len(*dishes)-1]
            (*dishes)[len(*dishes)-1] = Dish{}
            (*dishes) = (*dishes)[:len(*dishes)-1]
            return
        }
    }
}

func (order *Order) CalculateTotal() {
    (*order).Total = 0
    for _, dish := range (*order).Dishes {
        (*order).Total += dish.Price
    }
}



