package piscine

func LastRune(s string) rune {
	r := []rune(s)
	rc := 0
	for i := range s {
		rc = i + 1
	}
	return r[rc-1]
}
