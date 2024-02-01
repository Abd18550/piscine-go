package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int64) {
	if n == 0 {
		z01.PrintRune('0')
		return
	} else if n < 0 {
		z01.PrintRune('-')
		// Handle the special case of the minimum int64 value
		if n == -(1 << 63) {
			z01.PrintRune('9')
			n /= 10
		} else {
			n = -n
		}
	}

	printDigits(int(n))
}

func printDigits(n int) {
	if n == 0 {
		return
	}

	lastDigit := n % 10
	remainingDigits := n / 10

	printDigits(remainingDigits)

	z01.PrintRune(rune(lastDigit + '0'))
}
