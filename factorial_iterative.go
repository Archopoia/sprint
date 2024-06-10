package sprint

func FactorialIterative(n int) int {
	if n <= 1 {
		return 0
	}
	return n * FactorialIterative(n-1)

}