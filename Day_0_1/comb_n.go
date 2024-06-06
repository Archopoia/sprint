package sprint

import (
	"fmt"
)


// generateComb generates combinations recursively and adds them to the result slice.
func generateComb(start, length int, current string, result *[]string) {
	// Base case: if the current combination is of the desired length, add it to the result
	if length == 0 {
		*result = append(*result, current)
		return
	}

	// Recursive case: iterate through digits and build combinations
	for i := start; i <= 9; i++ {
		generateComb(i+1, length-1, current+fmt.Sprint(i), result)
	}
}

// CombN returns all combinations of length n composed of digits 0-9.
func CombN(n int) []string {
	// Initial result slice to hold all combinations
	var result []string

	// Start the recursive generation with an empty string and the full length n
	generateComb(0, n, "", &result)

	return result
}

// Recursive Function:

// generateComb takes three parameters: start (the current digit to start from), length (remaining length of the combination to be generated), and current (the current combination being built).
// If length is 0, it means we have built a combination of the required length, so we add it to the result.
// Otherwise, we iterate from start to 9, appending each digit to the current combination and recursively calling generateComb with updated parameters: the next digit (i+1), reduced length (length-1), and updated combination (current + fmt.Sprint(i)).
// Calling the Function:

// The recursive function is initially called with start as 0, the desired length n, and an empty current string.
// Output:

// The CombN function returns the result slice containing all valid combinations.
// The main function demonstrates usage by calling CombN with different values and printing the results.


// First Call to generateComb:

// generateComb(0, 3, "") is called to start the process.
// start is 0, length is 3, and current is an empty string "".
// Recursive Calls:

// First Level:

// We loop i from 0 to 9:
// For i = 0:
// Call generateComb(1, 2, "0") (next digit, reduced length, updated combination).
// For i = 1:
// Call generateComb(2, 2, "1").
// Continue similarly for i = 2 to i = 9.
// Second Level (for i = 0):

// In generateComb(1, 2, "0"):
// Loop i from 1 to 9:
// For i = 1:
// Call generateComb(2, 1, "01").
// For i = 2:
// Call generateComb(3, 1, "02").
// Continue similarly for i = 3 to i = 9.
// Third Level (for i = 0, i = 1):

// In generateComb(2, 1, "01"):
// Loop i from 2 to 9:
// For i = 2:
// Call generateComb(3, 0, "012").
// For i = 3:
// Call generateComb(4, 0, "013").
// Continue similarly for i = 4 to i = 9.
// When length is 0, combinations are added to result:
// generateComb(3, 0, "012") adds "012" to result.
// generateComb(4, 0, "013") adds "013" to result.
// Continue similarly until generateComb(10, 0, "019") adds "019" to result.
// Third Level (for i = 0, i = 2):

// In generateComb(3, 1, "02"):
// Loop i from 3 to 9:
// For i = 3:
// Call generateComb(4, 0, "023").
// For i = 4:
// Call generateComb(5, 0, "024").
// Continue similarly for i = 5 to i = 9.
// When length is 0, combinations are added to result:
// generateComb(4, 0, "023") adds "023" to result.
// generateComb(5, 0, "024") adds "024" to result.
// Continue similarly until generateComb(10, 0, "029") adds "029" to result.
// This process continues for each digit, ensuring all valid combinations are added.

// Completion:

// Once all recursive calls are complete, result will contain all combinations of length 3 with ascending digits.