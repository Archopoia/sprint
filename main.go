package main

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




func main() {
	fmt.Println(CombN(2))

}

// rune to string:
// runeValue := 'A'
// stringValue := string(runeValue)

// string to rune:
// stringValue := "A"
// runeValue := []rune(stringValue)[0]

// int to rune:
// intValue := 65
// runeValue := rune(intValue)

// rune to int:
// runeValue := 'A'
// intValue := int(runeValue)