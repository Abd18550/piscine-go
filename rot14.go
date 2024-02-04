package piscine

func Rot14(s string) string {
	result := make([]rune, len(s))
	for x, char := range s {
		if (char >= 'A' && char <= 'L') || (char >= 'a' && char <= 'l') {
			result[x] = char + 14
		} else if (char >= 'M' && char <= 'Z') || (char >= 'm' && char <= 'z') {
			result[x] = char - 12
		} else {
			result[x] = char
		}
	}
	return string(result)
}
