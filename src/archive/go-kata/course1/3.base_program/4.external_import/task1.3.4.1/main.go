package main

import (
    "errors"
    "github.com/shopspring/decimal"
)

func main() {
    
}


// DecimalSum — Adding to Decimals
func DecimalSum(a, b string) (string, error) {
    A, err := decimal.NewFromString(a)
    if err != nil {
        return A.String(), err
    }
    B, err := decimal.NewFromString(b)
    if err != nil {
        return B.String(), err
    }
    sum := decimal.Sum(A, B)
    return sum.String(), nil
}


// DecimalSubtract — Subtracting two Decimals
func DecimalSubtract(a, b string) (string, error) {
    A, err := decimal.NewFromString(a)
    if err != nil {
        return A.String(), err
    }
    B, err := decimal.NewFromString(b)
    if err != nil {
        return B.String(), err
    }
    return A.Sub(B).String(), nil
}


// DecimalMultiply — Multiplying two Decimals
func DecimalMultiply(a, b string) (string, error) {
    A, err := decimal.NewFromString(a)
    if err != nil {
        return A.String(), err
    }
    B, err := decimal.NewFromString(b)
    if err != nil {
        return B.String(), err
    }
    return A.Mul(B).String(), nil
}


// DecimalDivide — Dividing two Decimals
func DecimalDivide(a, b string) (string, error) {
    A, err := decimal.NewFromString(a)
    if err != nil {
        return A.String(), err
    }
    B, err := decimal.NewFromString(b)
    if err != nil {
        return B.String(), err
    }
    if B.Equal(decimal.New(0,0)) {
        return B.String(), errors.New("Division by zero")
    }
    return A.Div(B).String(), nil
}


// DecimalRound — Rounding Decimal with given precision
func DecimalRound(a string, precision int32) (string, error) {
    A, err := decimal.NewFromString(a)
    if err != nil {
        return "", err
    }
    return A.Round(precision).String(), nil
}


// DecimalGreaterThan — Checking whether first Decimal is greater than second
func DecimalGreaterThan(a, b string) (bool, error) {
    A, err := decimal.NewFromString(a)
    if err != nil {
        return false, err
    }
    B, err := decimal.NewFromString(b)
    if err != nil {
        return false, err
    }
    return A.GreaterThan(B), nil
}


// DecimalLessThan — Checking whether first Decimal is less than second
func DecimalLessThan(a, b string) (bool, error) {
    A, err := decimal.NewFromString(a)
    if err != nil {
        return false, err
    }
    B, err := decimal.NewFromString(b)
    if err != nil {
        return false, err
    }
    return A.LessThan(B), nil
}


// DecimalEqual — Checking whether two Decimals are equal
func DecimalEqual(a, b string) (bool, error) {
    A, err := decimal.NewFromString(a)
    if err != nil {
        return false, err
    }
    B, err := decimal.NewFromString(b)
    if err != nil {
        return false, err
    }
    return A.Equal(B), nil
}