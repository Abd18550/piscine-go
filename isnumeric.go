package piscine

func IsNumeric(s string) bool {
	if s == "" {
		return false
	}
	r := []rune(s)
	for _, i := range r {
		if i >= '0' && i <= '9' {
			continue
		} else {
			return false
		}
	}
	return true
}
