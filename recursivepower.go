package piscine

func RecursivePower(r int, power int) int {
	if power < 0 || power > 20 {
		return 0
	}
	if power == 0 {
		return 1
	}

	return r * RecursivePower(r, power-1)
}
