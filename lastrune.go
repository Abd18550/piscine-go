package piscine

func LastRune(s string) rune {
	r := []rune(s)
	c := 0
	for i := range s {
		c = i + 1
	}
	return r[c-1]
}
