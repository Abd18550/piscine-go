package piscine

func AppendRange(min, max int) []int {
	if min >= max {
		return nil
	}

	results := make([]int, max-min)
	for i := range results {
		results[i] = min + i
	}

	return results
}
