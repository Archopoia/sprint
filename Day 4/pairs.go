package sprint

import (
	"fmt"
)

func Pairs() string {
	var result string
	for num1 := 0; num1 <99; num1++ {
		for num2 := num1+1; num2 <99; num2++ {
			result = fmt.Sprintf("%d %d, ", num1, num2)
		}
	}
	result = result[:len(result)-2]
	return result
}
// 	result := ""
// 	first := true

// 	for num1 := 0; num1 <= 99; num1++ {
// 		for num2 := num1 + 1; num2 <= 99; num2++ {
// 			if !first {
// 				result += ", "
// 			}
// 			result += fmt.Sprintf("%02d %02d", num1, num2)
// 			first = false
// 		}
// 	}

// 	return result
// }

