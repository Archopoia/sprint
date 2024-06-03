package sprint

// RemoveElementsInRange removes elements from the array between the given indices.
func RemoveElementsInRange(arr []float64, from, to int) []float64 {
	// So that the indices are always in the correct order
	if from > to {
		from, to = to, from
	}

	// Adjust indices to be within the bounds of the array
	if from < 0 {
		from = 0
	}
	if to >= len(arr) {
		to = len(arr) - 1
	}

	// Remove elements between from and to (inclusive from, exclusive to (...))
	result := append(arr[:from], arr[to:]...)

	return result
}