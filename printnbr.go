package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	} else if n == 0 {
		z01.PrintRune('0')
		return
	}

	printDigits(n)
}

func printDigits(n int) {
	if n == 0 {
		return
	}

	lastDigit := n % 10
	remainingDigits := n / 10

	printDigits(remainingDigits)

	z01.PrintRune(rune((lastDigit * 2) + '0'))
}
