package sprint

// and returns the resulting modified array.
func RemoveElementsInRange(arr []float64, from, to int) []float64 {
	// Ensure that from is less than or equal to to
	if from > to {
		from, to = to, from
	}

	// Adjust indices to be within the bounds of the array
	if from < 0 {
		from = 0
	}
	if from >= len(arr) {
		from = len(arr)
	}
	if to < 0 {
		to = 0
	}
	if to > len(arr) {
		to = len(arr)
	}

	// Remove elements between from and to (inclusive from, exclusive to)
	result := append(arr[:from], arr[to:]...)

	return result
}