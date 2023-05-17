package main

import "github.com/01-edu/z01"

func main() {
	for a := 0; a <= 9; a++ {
		z01.PrintRune(rune('0' + a))
	}
	z01.PrintRune('\n')
}
