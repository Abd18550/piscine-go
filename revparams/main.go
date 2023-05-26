package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:] // Exclude the program name itself

	// Reverse the order of arguments
	for i := len(args) - 1; i >= 0; i-- {
		arg := args[i]
		for _, ch := range arg {
			z01.PrintRune(ch)
		}
		z01.PrintRune('\n')
	}
}
