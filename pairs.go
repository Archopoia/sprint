package sprint

import (
	"fmt"
)

func Pairs(n int) string {
	result := ""
	first := true

	for num1 := 0; num1 <= n; num1++ {
		for num2 := num1 + 1; num2 <= n; num2++ {
			if !first {
				result += ", "
			}
			result += fmt.Sprintf("%02d %02d", num1, num2)
			first = false
		}
	}

	return result
}

func sprint() {
	n := 99
	result := Pairs(n)
	fmt.Println(result)
}