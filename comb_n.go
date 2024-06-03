package sprint

import (
	"fmt"
)


// CombN is a function that generates all possible combinations of n digits and returns them as a formatted string.
func CombN(n int) string {
	// Declaring a slice to store the combinations.
	var results []string
	// Calling the Combinations function to populate the results slice.
	Combinations(n, "", &results)
	// Formatting the results and returning the formatted string.
	return formatResults(results)
}

// Combinations is a recursive function that generates combinations of digits.
// It takes an integer n (number of digits to generate), a prefix (current combination being built),
// and a pointer to a slice of strings to store the results.
func Combinations(n int, prefix string, results *[]string) {
	// Base case: if n is 0, add the current prefix to the results slice and return.
	if n == 0 {
		*results = append(*results, prefix)
		return
	}
	// Loop through numbers 0 to 9 to generate new combinations.
	for num := 0; num < 10; num++ {
		// Creating a new prefix by appending the current number to the existing prefix.
		newPrefix := prefix + fmt.Sprintf("%d", num)
		// Recursively calling Combinations with n-1 and the new prefix.
		Combinations(n-1, newPrefix, results)
	}
}

// formatResults is a function that formats a slice of strings into a single string,
// with each combination separated by a comma and a space.
func formatResults(results []string) string {
	// Declaring a variable to store the formatted string.
	var formatted string
	// Looping through the results slice.
	for i, result := range results {
		// Adding a comma and a space before each element except the first one.
		if i > 0 {
			formatted += ", "
		}
		// Adding the current result to the formatted string.
		formatted += result
	}
	// Returning the formatted string.
	return formatted
}



// First Call to Combinations(2, "", &results)

// n is not 0, so it enters the for loop, iterating num from 0 to 9.
// First Iteration with num = 0

// newPrefix becomes "0".
// Combinations(1, "0", &results) is called recursively.
// Second Call to Combinations(1, "0", &results)

// n is still not 0, so it enters the for loop again, iterating num from 0 to 9.
// First Iteration with num = 0 (Nested Loop)

// newPrefix becomes "00".
// Combinations(0, "00", &results) is called recursively.
// Third Call to Combinations(0, "00", &results)

// Now n is 0, so "00" is appended to results.
// results now contains ["00"].
// Back to Second Call

// The loop continues with num = 1.
// newPrefix becomes "01".
// Combinations(0, "01", &results) is called.
// Fourth Call to Combinations(0, "01", &results)

// n is 0, so "01" is appended to results.
// results now contains ["00", "01"].
// Continuing Nested Loop

// This process repeats for num from 2 to 9, generating "02", "03", ..., "09".
// After the loop completes, results contains ["00", "01", "02", "03", "04", "05", "06", "07", "08", "09"].
// Back to First Call

// The loop continues with num = 1, and newPrefix becomes "1".
// Combinations(1, "1", &results) is called.
// Repeating Process for Prefix "1"

// This process repeats similarly, generating "10", "11", ..., "19".
// After this, results contains ["00", "01", ..., "09", "10", "11", ..., "19"].
// Continuing Loop in First Call

// This process repeats for num from 2 to 9, generating combinations like "20", "21", ..., "29", "30", ..., "99".
// Final Results

// After all iterations, results contains all 2-digit combinations from "00" to "99".
// Formatting Results

// formatResults(results) is called to format the combinations.
// It loops through results and constructs a single string with combinations separated by ", ".