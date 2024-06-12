package sprint


// Find the least common multiple
func GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Function to calculate the LCM of two numbers
func LCM(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	gcd := GCD(a, b)
	return (a * b) / gcd
}