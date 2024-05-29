package sprint

func FindDividend(from, to, divisor int) int {

	result := 0
	for i := from; i < to; i++ {
		if i % divisor == 0 {
			result = i
		} else {
			result = -1

		}
	}

	return result
}