package piscine

func StrRev(s string) string {
	word := len(s) - 1
	revers := 0
	newStr := make([]rune, len(s))
	for i := word; i >= 0; i-- {
		newStr[revers] = rune(s[i])
		revers++
	}
	return string(newStr)
}
