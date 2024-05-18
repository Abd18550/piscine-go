package main

import (
	"os"
)

func main() {
	if len(os.Args) == 4 {
		arg1, err1 := Atoi(os.Args[1])
		arg2, err2 := Atoi(os.Args[3])
		if err1 != nil || err2 != nil {
			return
		}
		operator := os.Args[2]
		var result int
		num := 9223372036854775807

		if (arg1 >= num || arg2 >= num) || (arg1 <= -num || arg2 <= -num) {
			return
		}

		switch operator {
		case "+":
			result = arg1 + arg2
		case "-":
			result = arg1 - arg2
		case "*":
			result = arg1 * arg2
		case "/":
			if arg2 == 0 {
				os.Stdout.WriteString("No division by 0" + "\n")
				return
			}
			result = arg1 / arg2
		case "%":
			if arg2 == 0 {
				os.Stdout.WriteString("No modulo by 0" + "\n")
				return
			}
			result = arg1 % arg2
		default:
			return
		}
		if result < num && result > -num {
			os.Stdout.WriteString(Itoa(result) + "\n")
		}
	}
}

func Atoi(str string) (int, error) {
	var result int
	var isNig bool
	if rune(str[0]) == '-' {
		isNig = true
		str = str[1:]
	}
	for _, char := range str {
		num := char - '0'
		if num > 9 || num < 0 {
			return 0, os.ErrInvalid
		}
		result = int(num) + result*10
	}
	if isNig {
		result = -result
	}
	return result, nil
}

func Itoa(n int) string {
	var result string
	var isNig bool
	if n < 0 {
		isNig = true
		n = -n
	}
	if n == 0 {
		return "0"
	}
	for n > 0 {
		digit := n % 10
		result = string('0'+digit) + result
		n = n / 10
	}
	if isNig == true {
		result = "-" + result
	}
	return result
}
