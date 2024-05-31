package sprint

import (
	"fmt"
)

func Combinations() string {
	var result string
	for num1 := 0; num1 < 10; num1++ {
		for num2 := num1+1; num2 < 10; num2++ {
			for num3 := num2+1; num3 < 10; num3++ {
				result += fmt.Sprintf("&d&d&d, ", num1, num2, num3)
			}
		}
	}
	result = result[:len(result)-2]
	return result
}

// 	result := ""
// 	for i := 0; i < 10; i++ {
// 		for j := i + 1; j < 10; j++ {
// 			for k := j + 1; k < 10; k++ {
// 				result += fmt.Sprintf("%d%d%d", i, j, k)
// 				if i != 7 || j != 8 || k != 9 { // Check to avoid trailing comma, another way than my "first" condition
// 					result += ", "
// 				}
// 			}
// 		}
// 	}
// 	return result
// }