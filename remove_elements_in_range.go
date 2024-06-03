package sprint

func RemoveElementsInRange(arr []float64, from, to int) []float64 {
    n := len(arr)

    // If both indices are out of bounds or their range covers the entire array, return an empty array
    if (from >= n && to >= n) || (from < 0 && to < 0) {
        return []float64{}
    }

    // Handle negative indices and indices beyond the array length
    if from < 0 {
        from = 0
    } else if from >= n {
        from = n
    }
    if to < 0 {
        to = 0
    } else if to >= n {
        to = n
    }

    // Ensure from is less than or equal to to
    if from > to {
        from, to = to, from
    }

    // Create a new array to store the result
    var result []float64

    // Append elements before the from index
    for i := 0; i < from; i++ {
        result = append(result, arr[i])
    }

    // Append elements from the to index onward
    for i := to; i < n; i++ {
        result = append(result, arr[i])
    }

    return result
}