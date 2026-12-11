package main

import "github.com/mewzax/gocolors"

func main() {}

// ColorizeRed — функция, которая принимает строку и возвращает ее в красном цвете.
func ColorizeRed(a string) string {
    return gocolors.Colorize(gocolors.Red, a)
}

// ColorizeGreen — функция, которая принимает строку и возвращает ее в зеленом цвете.
func ColorizeGreen(a string) string {
    return gocolors.Colorize(gocolors.Green, a)
}

// ColorizeBlue — функция, которая принимает строку и возвращает ее в синем цвете.
func ColorizeBlue(a string) string {
    return gocolors.Colorize(gocolors.Blue, a)
}

// ColorizeYellow — функция, которая принимает строку и возвращает ее в желтом цвете.
func ColorizeYellow(a string) string {
    return gocolors.Colorize(gocolors.Yellow, a)
}

// ColorizeMagenta — функция, которая принимает строку и возвращает ее в пурпурном цвете.
func ColorizeMagenta(a string) string {
    return gocolors.Colorize(gocolors.Magenta, a)
}

// ColorizeCyan — функция, которая принимает строку и возвращает ее в голубом цвете.
func ColorizeCyan(a string) string {
    return gocolors.Colorize(gocolors.Cyan, a)
}

// ColorizeWhite — функция, которая принимает строку и возвращает ее в белом цвете.
func ColorizeWhite(a string) string {
    return gocolors.Colorize(gocolors.White, a)
}

// ColorizeCustom — функция, которая принимает строку и RGB значения цвета и возвращает ее в пользовательском цвете.
func ColorizeCustom(a string, r, g, b uint8) string {
    R, G, B := int(r), int(g), int(b)
    return gocolors.Colorize(gocolors.RGB(R, G, B), a)
}