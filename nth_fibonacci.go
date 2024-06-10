package sprint

func NthFibonacci(index int) int {
	result := index + NthFibonacci(index-1) + NthFibonacci(index-2)
	if result < 0 {
		result = index
	}
	if index < 0 {
		result = -1
	}
	// Recursive case
	return result
}