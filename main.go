package main

import (
	"fmt"
)


func SimpleStrToInt(s string) int {
	var result int
	for i := 0; i < len(s); i++ {
		// Ensure the character is a digit
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		// Convert character to its numeric value and accumulate
		result = result*10 + int(s[i]-'0')
	}
	return result
}

func main() {
	fmt.Println(SimpleStrToInt("0000000012345")) // Output: 12345
	fmt.Println(SimpleStrToInt("12345"))         // Output: 12345
	fmt.Println(SimpleStrToInt("00123"))         // Output: 123
	fmt.Println(SimpleStrToInt("abc"))           // Output: 0
}

