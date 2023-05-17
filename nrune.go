package piscine

func NRune(s string, n int) rune {
	r := []rune(s)
	rc := 0
	for i := range s {
		rc = i + 1
	}
	if n <= rc && n-1 >= 0 {
		return r[n-1]
	} else {
		return 0
	}
}
