package sprint


func RemoveDuplicates(arr []int) []int {
    // Initialize a map to track seen elements
    seen := map[int]bool{}
    // Result slice
    result := []int{}

    // Iterate over the input array
    for i := 0; i <= len(arr); i++ {
        // Check if the element is in the map
        if _, ok := seen[arr[i]]; !ok { // Index out of range error potential
            // Add element to the result slice
            result = append(result, arr[i])
            // Mark the element as seen
            seen[arr[i]] = true
        }
    }

    // Return the result slice
    return result
}

