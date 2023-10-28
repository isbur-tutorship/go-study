package main

type Summable interface {
    float64 | int | string
}

func main() {}

func Operate (f func(xs ...interface{}) interface{}, i ...interface{}) interface{} {
    return f(i...)
}

func Concat (xs ...interface{}) interface{} {
    return Sum(xs...)
}

func Sum (is ...interface{}) interface{} {
    switch is[0].(type) {
        case int:
            return sum(InterfaceToSummableSlice[int](is...)...)
        case float64:
            return sum(InterfaceToSummableSlice[float64](is...)...)
        case string:
            return sum(InterfaceToSummableSlice[string](is...)...)
        default:
            return nil
    }
}

func InterfaceToSummableSlice[V Summable](is ...interface{}) []V {
    xs := make([]V, len(is), len(is))
    for i, x := range is {
        xs[i] = x.(V)
    }
    return xs
}

func sum[V Summable](xs ...V) V {
    var s V
    for _, x := range xs {
        s += x
    }
    return s
}