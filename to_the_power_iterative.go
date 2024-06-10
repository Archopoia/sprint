package sprint

func ToThePowerIterative(n int, power int) int {
	if power < 0 || n < 0 {
		// Factorial of a poweregative number is undefined
		return 0
	}
	return n ^ power

}