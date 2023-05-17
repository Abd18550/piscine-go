package piscine

func Index(s string, toFind string) int {
	sLet := []rune(s)
	toFindLet := []rune(toFind)
	sLetCon := 0
	toFindLetCon := 0
	for range sLet {
		sLetCon++
	}
	for range toFindLet {
		toFindLetCon++
	}
	for i := 0; i <= sLetCon-toFindLetCon; i++ {
		if toFind == s[i:i+toFindLetCon] {
			return i
		}
	}
	return -1
}
