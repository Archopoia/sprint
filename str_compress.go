package sprint

import (
	"fmt"
)

// Function to compress a string
func StrCompress(input string) string {
	if len(input) == 0 { // Handle empty string case
		return ""
	}

	result := "" // Initialize the result string
	count := 1   // Counter for consecutive characters, start from 1
	for i := 1; i < len(input); i++ {
		if input[i] == input[i-1] {
			// If the character is the same as the previous one, increment the count
			count++
		} else {
			// If the character changes, add the previous character and its count to the result
			if count > 1 {
				result += fmt.Sprintf("%d", count) // Add count if more than 1
			}
			result += string(input[i-1]) // Add the character
			count = 1 // Reset the count for the new character
		}
	}

	// Add the last character and its count to the result
	if count > 1 {
		result += fmt.Sprintf("%d", count) // Add count if more than 1
	}
	result += string(input[len(input)-1]) // Add the last character

	return result
}

