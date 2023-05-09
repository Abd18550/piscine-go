package piscine

func RecursiveFactorial(index int) int {
	if index < 0 {
		return 0
	}
	if index == 0 {
		return 1
	}
	if index == 1 {
		return 1
	}
	if index > 1 {
		result = index * RecursiveFactorial(index-1)
		return result
	}
	if result > 1000000000000000000 {
	return 0
	}
}
