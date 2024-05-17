package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	var arr []int
	var found1 bool
	var found2 bool
	if len(a) >= 3 {
		for index, num := range a[:len(a)-2] {
			if num > 0 && a[index+1] < 0 && a[index+2] > 0 {
				return false
			} else if num < 0 && a[index+1] > 0 && a[index+2] < 0 {
				return false
			}
		}
	}
	for index, num := range a[:len(a)-1] {
		result := f(num, a[index+1])
		arr = append(arr, result)
	}
	for _, num := range arr {
		if num == 1 {
			found1 = true
		}
		if num == -1 {
			found2 = true
		}
	}
	if found1 == true && found2 == true {
		return false
	} else {
		return true
	}
}

func f(a, b int) int {
	if a > b {
		return 1
	} else if a == b {
		return 0
	} else {
		return -1
	}
}
