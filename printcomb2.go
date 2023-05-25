package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for i := '0'; i <= '9'; i++ {
		for z := '0'; z <= '9'; z++ {
			for x := '0'; x <= '9'; x++ {
				for y := '0'; y <= '9'; y++ {
					if (i*10)+z < (x*10)+y {
						z01.PrintRune(i)
						z01.PrintRune(z)
						z01.PrintRune(' ')
						z01.PrintRune(x)
						z01.PrintRune(y)

						if i < '9' || z < '8' || x < '9' || y < '9' {
							z01.PrintRune(',')
							z01.PrintRune(' ')

						}
					}
				}
			}
		}
	}
	z01.PrintRune('\n')
}
