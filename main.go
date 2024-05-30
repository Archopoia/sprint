package main

import (
	"fmt"
)

func AlphaNumber(n int) string {
	if n == 0 {
		return "a"
	}

	negative := false
	if n < 0 {
		negative = true
		n = -n // so that it gives back the n-equivalent letter
	}

	result := ""
	for n > 0 {
		digit := n % 10 //gets the last digit of the number n.
		result = digitToChar(digit) + result //converts this digit to the corresponding letter (a-j). The resulting character is added to the front of the result string.
		n /= 10 //removes the last digit from n, effectively shifting the number to the right.
	}

	if negative {
		result = "-" + result
	}

	return result
}

	// Convert digit to letter
func digitToChar(d int) string {
	return string('a' + d)
}

// First Iteration:

// n = 1234
// digit := 1234 % 10 → digit = 4
// result = digitToChar(4) + result → result = "e"
// n /= 10 → n = 123
// Second Iteration:

// n = 123
// digit := 123 % 10 → digit = 3
// result = digitToChar(3) + result → result = "de"
// n /= 10 → n = 12
// Third Iteration:

// n = 12
// digit := 12 % 10 → digit = 2
// result = digitToChar(2) + result → result = "cde"
// n /= 10 → n = 1
// Fourth Iteration:

// n = 1
// digit := 1 % 10 → digit = 1
// result = digitToChar(1) + result → result = "bcde"
// n /= 10 → n = 0
// Loop exits as n is now 0.



func main() {
	fmt.Println(AlphaNumber(47))
		fmt.Println(AlphaNumber(-321))
			fmt.Println(AlphaNumber(-2345))
}
