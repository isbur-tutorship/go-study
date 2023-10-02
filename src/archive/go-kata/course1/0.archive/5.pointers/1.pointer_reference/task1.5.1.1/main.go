package main

func main(){}

// Add должна принимать два целых числа и возвращать указатель на результат их сложения.
func Add(a, b int) *int {
    c := a + b
    return &c
}

// Max должна принимать срез целых чисел и возвращать указатель на максимальное число в этом срезе.
func Max(numbers []int) *int {
    var max int = numbers[0]
    for i := 1; i < len(numbers); i++ {
        if numbers[i] > max {
            max = numbers[i]
        }
    }
    return &max
}

// IsPrime должна принимать целое число и возвращать указатель на логическое значение, которое указывает, является ли число простым.
func IsPrime(number int) *bool {
    var answer bool = true
    if number <= 1 {
        answer = false
        return &answer
    }
    for i := 2; i*i <= number; i++ {
        if float64(number) / float64(i) -
        float64(number / i) == 0{
            answer = false
            return &answer
        }
    }
    return &answer
}

// ConcatenateStrings должна принимать срез строк и возвращать указатель на строку, которая является результатом их конкатенации
func ConcatenateStrings(strs []string) *string {
    var answer string
    for _, item := range strs {
        answer += item
    }
    return &answer
}