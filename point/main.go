package main

import "github.com/01-edu/z01"

func setPoint(x, y *int) {
	*x = 42
	*y = 21
}

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func ad(r rune) {
	z01.PrintRune(r)
}

func main() {
	var x int
	var y int
	setPoint(&x, &y)

	printStr("x = ")
	ad(52)
	ad(50)
	printStr(", y = ")
	ad(50)
	ad(49)
	z01.PrintRune('\n')
}
