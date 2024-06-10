package sprint

func NthFibonacci(index int) int {
	return index + NthFibonacci(index-1) + NthFibonacci(index-2)
}