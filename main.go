package main

import (
	"fmt"
)


func SimpleStrToInt(s string) int {
	var result int
	for i := 0; i < len(s); i++ { //add until it's the same length
		// Inside the loop, we check if the character is a digit. If not, we return 0 immediately, indicating an invalid number string.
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

// First Iteration (i = 0):

// Current character: '0'
// Check if '0' is a digit: Yes ('0' >= '0' and '0' <= '9')
// Convert character to integer: '0' - '0' = 0
// Update result: result = result * 10 + 0 → result = 0 * 10 + 0 → result = 0
// Second Iteration (i = 1):

// Current character: '0'
// Check if '0' is a digit: Yes
// Convert character to integer: '0' - '0' = 0
// Update result: result = result * 10 + 0 → result = 0 * 10 + 0 → result = 0
// Third Iteration (i = 2):

// Current character: '0'
// Check if '0' is a digit: Yes
// Convert character to integer: '0' - '0' = 0
// Update result: result = result * 10 + 0 → result = 0 * 10 + 0 → result = 0
// Fourth Iteration (i = 3):

// Current character: '0'
// Check if '0' is a digit: Yes
// Convert character to integer: '0' - '0' = 0
// Update result: result = result * 10 + 0 → result = 0 * 10 + 0 → result = 0
// Fifth Iteration (i = 4):

// Current character: '0'
// Check if '0' is a digit: Yes
// Convert character to integer: '0' - '0' = 0
// Update result: result = result * 10 + 0 → result = 0 * 10 + 0 → result = 0
// Sixth Iteration (i = 5):

// Current character: '0'
// Check if '0' is a digit: Yes
// Convert character to integer: '0' - '0' = 0
// Update result: result = result * 10 + 0 → result = 0 * 10 + 0 → result = 0
// Seventh Iteration (i = 6):

// Current character: '0'
// Check if '0' is a digit: Yes
// Convert character to integer: '0' - '0' = 0
// Update result: result = result * 10 + 0 → result = 0 * 10 + 0 → result = 0
// Eighth Iteration (i = 7):

// Current character: '1'
// Check if '1' is a digit: Yes
// Convert character to integer: '1' - '0' = 1
// Update result: result = result * 10 + 1 → result = 0 * 10 + 1 → result = 1
// Ninth Iteration (i = 8):

// Current character: '2'
// Check if '2' is a digit: Yes
// Convert character to integer: '2' - '0' = 2
// Update result: result = result * 10 + 2 → result = 1 * 10 + 2 → result = 12
// Tenth Iteration (i = 9):

// Current character: '3'
// Check if '3' is a digit: Yes
// Convert character to integer: '3' - '0' = 3
// Update result: result = result * 10 + 3 → result = 12 * 10 + 3 → result = 123
// Eleventh Iteration (i = 10):

// Current character: '4'
// Check if '4' is a digit: Yes
// Convert character to integer: '4' - '0' = 4
// Update result: result = result * 10 + 4 → result = 123 * 10 + 4 → result = 1234
// Twelfth Iteration (i = 11):

// Current character: '5'
// Check if '5' is a digit: Yes
// Convert character to integer: '5' - '0' = 5
// Update result: result = result * 10 + 5 → result = 1234 * 10 + 5 → result = 12345