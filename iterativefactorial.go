package piscine

func IterativeFactorial(nb int) int {
	if nb < 0 {
		return 0
	}
	result := 1
	for i := 1; i < nb+1; i++ {
		if result > 1000000000000000000 {
			return 0
		}
		result = result * i
	}
	return result
}
