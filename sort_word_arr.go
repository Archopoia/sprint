package sprint


func SortWordArr(a []string) []string {
	// Iterate over each element in the slice
	for i := 0; i < len(a); i++ {
		// Compare the current element with the next one
		for j := i + 1; j < len(a); j++ {
			// If the current element is greater than the next, swap them
			if a[i] > a[j] {

				temp := a[i]
				a[i] = a[j]
				a[j] = temp
			}
		}
	}
	return a
}

