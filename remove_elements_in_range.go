package sprint

// Removes elements in the array between the given indices.
func RemoveElementsInRange(arr []float64, from, to int) []float64 {
	length := len(arr) //gives back the length of the array when used with a slice (arr []float64)

	// make it within the bounds
	if from < 0 {
		from = 0 //cannot be under 0
	} else if from >= length { // cannot be beyond the array's bound, thus substract 1 to it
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

	// Create the result array
	var result []float64

	// Append elements before the 'from' index and after the 'to' index
	result = append(result, arr[:from]...)
	if to+1 < length {
		result = append(result, arr[to+1:]...)
	}

	return result
}