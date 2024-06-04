package sprint

// NbrBase converts an integer n to a string representation in the given base.
func NbrBase(n int, base string) string {
	// Check if the base is valid
	if !isValidBase(base) {
		return "NV" // Return "NV" if the base is not valid
	}

	// Special case for zero
	if n == 0 {
		return string(base[0]) // Return the first character of the base if n is zero
	}

	result := ""
	isNegative := n < 0 // Check if the number is negative
	if isNegative {
		n = -n // Work with the absolute value of n
	}

	baseLen := len(base) // Length of the base string

	// Convert the number to the specified base
	for n > 0 {
		remainder := n % baseLen // Get the remainder of n divided by base length
		result = string(base[remainder]) + result // Prepend the corresponding base character to the result
		n /= baseLen // Update n to be the quotient of n divided by base length
	}

	if isNegative {
		result = "-" + result // Prepend a minus sign if the original number was negative
	}

	return result
}

// isValidBase checks if the given base string is valid
func isValidBase(base string) bool {
	// A valid base must have at least 2 unique characters
	if len(base) < 2 {
		return false
	}

	uniqueChars := map[rune]bool{} // Map to track unique characters
	for _, char := range base {
		// Base should not contain '+' or '-'
		if char == '+' || char == '-' {
			return false
		}
		// Check for unique characters
		if uniqueChars[char] {
			return false
		}
		uniqueChars[char] = true
	}

	return true
}