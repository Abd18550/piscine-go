package piscine

func IsUpper(s string) bool {
	if s == "" {
		return false
	}
	r := []rune(s)
	for _, i := range r {
		if i >= 'A' && i <= 'Z' {
			continue
		} else {
			return false
		}
	}
	return true
}
