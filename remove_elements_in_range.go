package sprint

// RemoveElementsInRange removes elements in the array between the given indices.
func RemoveElementsInRange(arr []float64, from, to int) []float64 {
	length := len(arr) // gives back the length of the array when used with a slice (arr []float64)

	// make it within the bounds
	if from < 0 {
		from = 0 // cannot be under 0
	} else if from >= length { // cannot be beyond the array's bound, thus subtract 1 from it
		from = length - 1
	}

	if to < 0 {
		to = 0
	} else if to >= length {
		to = length - 1
	}

	// So that the indices are always in the correct order
	if from > to {
		from, to = to, from
	}

	// If the entire array is to be removed, return an empty slice
	if from == 0 && to == length-1 {
		return []float64{}
	}

	// Create the result array
	var result []float64

	// Append elements before the 'from' index and after the "to" index
	result = append(result, arr[:from]...) // arr[:from]... = slice of the original array that includes all elements up to "from". Appends this to "result"
	if to+1 < length { // checks if there are elements after the "to" index
		result = append(result, arr[to+1:]...) // arr[to+1:]... == slice including all elements after "to"
	}

	return result
}