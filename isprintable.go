package piscine

func IsPrintable(s string) bool {
	if s == "" {
		return false
	}
	r := []rune(s)
	for _, i := range r {
		if i >= 32 && i <= 127 {
			continue
		} else {
			return false
		}
	}
	return true
}
