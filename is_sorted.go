package sprint


func StrCompare(a, b string) int {
	if a == b {
		return 0
	}
	if a < b {
		return -1
	}
	return 1
}

// IsSorted checks if the slice of strings is sorted based on the comparison function f
func IsSorted(f func(a, b string) int, arr []string) bool {
	n := len(arr) // Get the length of the slice
	if n < 2 {

		return true // A slice with less than 2 elements is always sorted
	}

	// Check if sorted in ascending order
	isAscending := true
	for i := 1; i < n; i++ {
		if f(arr[i-1], arr[i]) > 0 {

			isAscending = false // If any element is greater than the next, it's not ascending
			break
		}
	}

	// Check if sorted in descending order
	isDescending := true
	for i := 1; i < n; i++ {
		if f(arr[i-1], arr[i]) < 0 {
			isDescending = false // If any element is less than the next, it's not descending
			break
		}
	}

	return isAscending && isDescending // Return true if sorted in either order
}