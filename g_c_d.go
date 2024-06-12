package sprint

// Tkes two integers and returns their greatest common divisor
func GCD(a, b int) int {
	// Ensure a and b are positive
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}

	// Algorithm for finding GCD
	for b != 0 {
		a, b = b, a%b
	}
	return a
}