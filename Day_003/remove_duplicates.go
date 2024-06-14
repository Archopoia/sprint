package sprint

func RemoveDuplicates(arr []int) []int {
    // Initialize a map to track seen elements
    seen := make(map[int]bool)
    // Result slice
    result := []int{}

    // Iterate over the input array
    for _, value := range arr {
        // Check if the element is in the map
        if !seen[value] {
            // Add element to the result slice
            result = append(result, value)
            // Mark the element as seen
            seen[value] = true
        }
    }

    // Return the result slice
    return result
}
