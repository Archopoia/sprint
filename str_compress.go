package sprint

import (
	"fmt"
)

// Function to compress a string
func StrCompress(input string) string {
	result := "" // Initialize the result string
	count := 0   // Counter for consecutive characters
	char := rune(0) // Placeholder for the current character

	for i := 0; i < len(input); i++ {
		if i == 0 || input[i] != input[i-1] {
			// If the character changes, add the previous character and its count to the result
			if count > 1 {
				result += fmt.Sprintf("%d", count) + string(char)
			} else if count == 1 {
				result += string(char)
			}
			char = rune(input[i])
			count = 1
		} else {
			// If the character is the same as the previous one, increment the count
			count++
		}
	}

	// Add the last character and its count to the result
	if count > 1 {
		result += fmt.Sprintf("%d", count) + string(char)
	} else if count == 1 {
		result += string(char)
	}

	return result
}
