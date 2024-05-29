package sprint

func FindDividend(from, to, divisor int) int {

	result := 0
	if from > to || from && to < 0 {
		result = -1
	}
	for i := from; i < to; i++ {
		if i % divisor == 0 {
			result = i
		} else {
			result = -1

		}
	}

	return result
}