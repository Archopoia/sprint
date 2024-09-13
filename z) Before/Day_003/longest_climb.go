package sprint

func LongestClimb(arr []int) []int {
	// If the array is empty, return an empty array
	if len(arr) == 0 {
		return []int{}
	}

	// Initialize variables to keep track of the longest and current increasing subarrays
	longest := []int{}
	current := []int{arr[0]}

	// Iterate through the array starting from the second element
	for i := 1; i < len(arr); i++ {
		// If the current element is greater than the previous, add it to the current subarray
		if arr[i] > arr[i-1] {
			current = append(current, arr[i])
		} else {
			// If the current subarray is longer than the longest found so far, update the longest subarray
			if len(current) > len(longest) {
				longest = current
			}
			// Start a new subarray with the current element
			current = []int{arr[i]}
		}
	}

	// After the loop, check if the last current subarray is the longest
	if len(current) > len(longest) {
		longest = current
	}

	// Return the longest increasing contiguous subarray
	return longest
}

