package sprint

func FactorialRecursive(n int) int {
	if n < 0 {
		// Factorial of a negative number is undefined
		return 0
	}
	if n == 0 {
		// By definition, 0! is 1
		return 1
	}
	return n * FactorialRecursive(n-1)

}