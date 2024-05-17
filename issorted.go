package main

import (
	"fmt"
)

func main() {
	a1 := []int{0, 1, 2, 3, 4, 5}
	a2 := []int{0, 2, 1, 3}

	result1 := IsSorted(f, a1)
	result2 := IsSorted(f, a2)

	fmt.Println(result1)
	fmt.Println(result2)
}

func IsSorted(f func(a, b int) int, a []int) bool {

	for index, num1 := range a[:len(a)-1] {
		result := f(num1, a[index+1])
		if result >= 0 {
			return false
		}
	}
	return true
}
func f(a, b int) int {
	return a - b
}
