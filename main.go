package main

import (
	"fmt"
)

func Combinations(n int) string {
	result := ""
	first := true

	for i := 0; i <= n; i++ {
		strNum := fmt.Sprintf("%03d", i) // Convert number to a "zero-padded string" (000). Also it HAD to be put before strNum otherwise it was undefined. "S"printf formats and returns a string WITHOUT printing it for real

		n1 := strNum[0] // Take out the First digit as byte
		n2 := strNum[1] // Take out the Second digit as byte
		n3 := strNum[2] // Take out the Third digit as byte

		// Check if all digits are equal
		if n1 == n2 && n2 == n3 {
			continue
		}
		// Check if the digits are a descending sequence
		if n1 > n2 && n2 > n3 {
			continue
		}

		if !first {
			result += ", "
		}
		result += strNum
		first = false
		fmt.Printf("%03d\n", i)
	}

	return result
}

func main() {
	result := Combinations(999)
	fmt.Println(result)
}
