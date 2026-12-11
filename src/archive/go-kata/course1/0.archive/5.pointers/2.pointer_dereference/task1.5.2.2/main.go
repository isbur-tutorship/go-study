package main

func main(){}

// Factorial — функция должна принимать указатель на переменную типа int, содержащую число, для которого необходимо вычислить факториал. Функция должна вычислять факториал числа и возвращать результат.
func Factorial(n *int) int {
    if *n == 0 {
        return 1
    } 
    var result int = 1
    for i := 1; i <= *n; i++ {
        result *= i
    }
    return result
}

func isPalindrome(str *string) bool {
    for i := 0; i < len(*str) / 2; i++ {
        if (*str)[i] != (*str)[len(*str) - i - 1] {
            return false
        }
    }
    return true
}


// CountOccurrences — Функция должна принимать указатель на переменную типа []int, содержащую срез чисел, в котором необходимо посчитать количество вхождений числа, переданного вторым аргументом — указателем на переменную типа int. Функция должна вернуть количество вхождений числа в срез.
func CountOccurrences(numbers *[]int, target *int) int {
    var counter int = 0
    for i := 0; i < len(*numbers); i++ {
        if (*numbers)[i] == *target {
            counter++
        }
    }
    return counter
}


// ReverseString будет изменять порядок символов в строке на обратный.
func ReverseString(str *string) string {
    var n int = len(*str)
    var newStr string
    for i := 0; i < n; i++ {
        newStr += string((*str)[n-i-1])
    }
    return newStr
}