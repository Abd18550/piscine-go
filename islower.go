package piscine

func IsLower(s string) bool {
	if s == "" {
		return false
	}
	r := []rune(s)
	for _, ch := range r {
		if ch >= 'a' && ch <= 'z' {
			continue
		} else {
			return false
		}
	}
	return true
}
