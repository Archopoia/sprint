package sprint

// import (
// 	"fmt"
// )


// CombN generates all possible combinations of n digits and returns them as a formatted string.
func CombN(n int) string {
	// Handle edge cases where n is less than or equal to 0
	if n <= 0 {
		return ""
	}

	// Initialize variables
	var results []string //results is an empty slice that will store the combinations.
	var prefix []byte //prefix is an empty byte slice used to build the current combination.

	// Recursive function to generate combinations
// This defines a recursive function Combinations that generates combinations.
// If n is 0, it means a complete combination is formed, and it is appended to results.
// Otherwise, it iterates through the digits '0' to '9', appending each digit to prefix, and recursively calling Combinations with n-1.
	var Combinations func(int)
	Combinations = func(n int) {
		if n == 0 {
			results = append(results, string(prefix))
			return
		}
		for num := byte('0'); num <= '9'; num++ {
			prefix = append(prefix, num)
			Combinations(n - 1)
			prefix = prefix[:len(prefix)-1]
		}
	}

	// Start generating combinations
	Combinations(n)

	// Format results into a single string
	return formatResults(results)
}

// formatResults formats a slice of strings into a single string with each combination separated by a comma.
func formatResults(results []string) string {
	// Join the results slice into a single string separated by ", "
	var formatted string
	for i, result := range results {
		if i > 0 {
			formatted += ", "
		}
		formatted += result
	}
	return formatted
}


// Detailed Recursive Steps (n = 2):
// First Call (n = 2):

// prefix = [] (empty)
// Loop through num = '0' to '9'.
// Second Call (n = 1):

// For num = '0', prefix = ['0']
// Loop through num = '0' to '9'.
// Third Call (n = 0):

// For num = '0', prefix = ['0', '0']
// Append string(prefix) -> "00" to results.
// Backtrack to prefix = ['0'].
// Continue Loop for Second Call:

// For num = '1', prefix = ['0', '1']

// Append "01" to results.

// Backtrack to prefix = ['0'].

// Repeat until all combinations with prefix '0' are generated.

// First Call Continues:

// For num = '1', prefix = ['1']
// Loop through num = '0' to '9' and repeat similar steps.
// Continue until all combinations (00 to 99) are generated.

// It concatenates all combinations into a single string separated by ", ".
// For n = 2, the result will be: "00, 01, 02, ..., 98, 99".