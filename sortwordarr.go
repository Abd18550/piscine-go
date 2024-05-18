package piscine

func SortWordArr(a []string) {
	lena := len(a)
	for i := 0; i < lena-1; i++ {
		min := i
		for j := i + 1; j < lena; j++ {
			if a[j] < a[min] {
				min = j
			}
		}
		if min != i {
			a[i], a[min] = a[min], a[i]
		}
	}
}
