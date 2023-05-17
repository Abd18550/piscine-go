package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	A := os.Args[1:]
	for _, R := range A {
		for _, Y := range R {
			z01.PrintRune(Y)
		}
		z01.PrintRune('\n')
	}
}
