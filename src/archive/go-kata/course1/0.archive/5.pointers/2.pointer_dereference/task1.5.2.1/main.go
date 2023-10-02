package main

func main(){}

// Dereference (n *int) int, которая принимает указатель на переменную типа int, разыменовывает его и возвращает результат.
func Dereference(n *int) int {
    return *n
}

// Sum (a,b *int) int должна принимать два указателя на переменные типа int, складывать их значения и возвращать результат.
func Sum(a,b *int) int {
    return *a + *b
}