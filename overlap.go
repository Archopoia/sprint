package sprint

func Overlap(arr1, arr2 []int) []int {
    elementCount := make(map[int]int)
    var result []int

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

    return result
}