package sprint

func Overlap(arr1, arr2 []int) []int {
    elementCount := make(map[int]int)
    result := []int{} // Initialize result as an empty array

    // Count occurrences of each element in arr1
    for _, num := range arr1 {
        elementCount[num]++
    }

    // Find common elements based on arr2 and count in elementCount
    for _, num := range arr2 {
        if count, found := elementCount[num]; found && count > 0 {
            result = append(result, num)
            elementCount[num]--
        }
    }

    // Sort the result array using a simple sorting algorithm (e.g., bubble sort)
    for i := 0; i < len(result); i++ {
        for j := 0; j < len(result)-i-1; j++ {
            if result[j] > result[j+1] {
                result[j], result[j+1] = result[j+1], result[j]
            }
        }
    }

    // Explicitly return an empty array if no common elements are found
    if len(result) == 0 {
        return []int{}
    }

    return result
}