package main

type Number interface {
    float64 | int
}

func main() {}

func Operate (f func(xs ...interface{}) interface{}, i ...interface{}) interface{} {
    return f(i...)
}

func Sum (is ...interface{}) interface{} {
    switch is[0].(type) {
        case int:
            return sum(InterfaceToNumberSlice[int](is...)...)
        case float64:
            return sum(InterfaceToNumberSlice[float64](is...)...)
        default:
            return nil
    }
}

func InterfaceToNumberSlice[V Number](is ...interface{}) []V {
    xs := make([]V, len(is), len(is))
    for i, x := range is {
        xs[i] = x.(V)
    }
    return xs
}

func sum[V Number](xs ...V) V {
    var s V = 0
    for _, x := range xs {
        s += x
    }
    return s
}