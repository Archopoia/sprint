package sprint

import (
	"fmt"
	"strings"
)

// Function to convert a numeric string s from a given base to an integer
func ConvertAnyToDec(s string, base string) int {
	// Check if the base is valid
	// The base must contain at least 2 unique characters and should not contain '+' or '-'
	if len(base) < 2 || strings.Contains(base, "+") || strings.Contains(base, "-") {
		return 0 // Return 0 if the base is invalid
	}

	// Create a map to store the value of each character in the base
	baseMap := make(map[rune]int)
	for i, char := range base {
		baseMap[char] = i // Map each character to its value (position in the base string)
	}

	// Check if the string s contains only characters in the base
	for _, char := range s {
		if _, ok := baseMap[char]; !ok {
			return 0 // Return 0 if any character in s is not in the base
		}
	}

	// Get the length of the base
	baseLength := len(base)
	// Initialize the result to 0
	result := 0

	// Convert the string s to an integer
	for _, char := range s {
		result = result*baseLength + baseMap[char] // Calculate the integer value
	}

	// Return the resulting integer
	return result
}