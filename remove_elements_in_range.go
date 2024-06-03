package sprint

func RemoveElementsInRange(arr []float64, from, to int) []float64 {
    n := len(arr)

    // Adjust indices to be within valid bounds
    if from < 0 {
        from = 0
    } else if from > n {
        from = n
    }
    if to < 0 {
        to = 0
    } else if to > n {
        to = n
    }

    // Ensure from is less than or equal to to
    if from > to {
        from, to = to, from
    }

    // Handle the case where the entire array is removed
    if from == 0 && to >= n {
        return []float64{}
    }

    // Create a new array to store the result
    var result []float64

    // Append elements before the from index
    for i := 0; i < from; i++ {
        result = append(result, arr[i])
    }

    // Append elements from the to index onward.
    for i := to; i < n; i++ {
        result = append(result, arr[i])
    }

    return result
}