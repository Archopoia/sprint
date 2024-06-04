package sprint


import (
	"math"
	"strings"
)

// ConvertAnyToAny converts a number `nbr` from base `baseFrom` to base `baseTo`.
func ConvertAnyToAny(nbr, baseFrom, baseTo string) string {
	fromBase := len(baseFrom) // Determine the base of the input number.
	toBase := len(baseTo)     // Determine the base of the output number.

	// Step 1: Convert from baseFrom to base 10
	base10Value := 0 // Initialize the base 10 value to 0.
	for i, char := range nbr {
		// Calculate the power for the current position (right to left).
		power := len(nbr) - i - 1

		// Find the numeric value of the current character in baseFrom.
		digitValue := strings.Index(baseFrom, string(char))

		// If the character is not found in baseFrom, it's an invalid input.
		if digitValue == -1 {
			return "Invalid input"
		}

		// Add the digit value times the base raised to the current power to the base 10 value.
		base10Value += digitValue * int(math.Pow(float64(fromBase), float64(power)))
	}

	// Step 2: Convert from base 10 to baseTo
	if base10Value == 0 {
		// If the base 10 value is 0, return the first character of baseTo (which represents 0).
		return string(baseTo[0])
	}

	result := "" // Initialize the result string.
	for base10Value > 0 {
		// Find the remainder when dividing by the target base, which gives the next digit.
		remainder := base10Value % toBase

		// Prepend the corresponding character from baseTo to the result string.
		result = string(baseTo[remainder]) + result

		// Update the base 10 value by integer dividing by the target base.
		base10Value /= toBase
	}

	return result
}