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

// sorts a slice of strings based on the comparison function f
func AdvancedSortWordArr(a []string, f func(a, b string) int) []string {
	n := len(a)
	// "Bubble Sort Algorithm"
	for i := 0; i < n; i++ {
		for j := 0; j < n-i-1; j++ {
			// Use the comparison function to determine the order
			if f(a[j], a[j+1]) > 0 {
				// Swap if the elements are in the wrong order
				a[j], a[j+1] = a[j+1], a[j]
			}
		}
	}
	return a // Return the sorted slice
}