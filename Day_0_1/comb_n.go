package sprint

import (
	"fmt"
)

// CombN generates all combinations of `n` digits without repeating digits.
func CombN(n int) []string {
	// Call the helper function genComb with initial parameters
	return genComb(n, "", 0, []string{})
}

// genComb is a helper function that uses recursion to generate the combinations.
// n: the total length of each combination
// current: the current combination being built
// start: the starting digit for the current position
// arr: the array that stores all combinations
func genComb(n int, current string, start int, arr []string) []string {
	// If the length of the current combination is equal to n,
	// append it to the result array and return the array
	if len(current) == n {
		arr = append(arr, current)
		return arr
	}

	// Iterate over digits from start to 9
	for i := start; i < 10; i++ {
		// Recursively call genComb to build the next digit in the combination
		arr = genComb(n, current+fmt.Sprint(i), i+1, arr)
	}

	// Return the final array of combinations
	return arr
}