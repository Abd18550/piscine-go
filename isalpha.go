package piscine

func IsAlpha(s string) bool {
	if s == "" {
		return false
	}
	r := []rune(s)
	for _, ch := range r {
		if ch >= 'a' && ch <= 'z' {
			continue
		} else if ch >= 'A' && ch <= 'Z' {
			continue
		} else if ch >= '0' && ch <= '9' {
			continue
		} else {
			return false
		}
	}
	return true
}
