package sprint

import (
	"fmt"
)

func Combinations() string {
	result := ""
	for i := 0; i < 10; i++ {
		for j := i + 1; j < 10; j++ {
			for k := j + 1; k < 10; k++ {
				result += fmt.Sprintf("%d%d%d", i, j, k)
				if i != 7 || j != 8 || k != 9 { // Check to avoid trailing comma, another way than my "first" condition
					result += ", "
				}
			}
		}
	}
	return result
}