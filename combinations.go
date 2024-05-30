package sprint

import (
	"fmt"
)

func Combinations(n int) string {
	result := ""
	first := true

	for i := 12; i <=789; i++ {
		n1 := i / 100       // First digit
		n2 := (i / 10) % 10 // Second digit
		n3 := i % 10        // Third digit

		// Check if all digits are equal
		if n1 == n2 && n2 == n3 {
			continue
		}
		// Check if the digits form a descending sequence
		if n1 > n2 && n2 > n3 {
			continue
		}

		if !first {
			result += ", "
		}
		result += fmt.Sprintf("%03d", i)
		first = false
		fmt.Printf("%03d\n", i)
	}

	return result
}