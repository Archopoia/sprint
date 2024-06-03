package sprint

//2D array = rows & columns [2][3] = [1,2,3][1,2,3]
func FilterBySum(arr [][]int, limit int) [][]int {
	result := [][]int

    // Iterate over the rows before it equals the length of the rows
    for i := 0; i < len(arr); i++ {
        sum := 0
        // Iterate over the columns
        for j := 0; j < len(arr[i]); j++ {
            sum += arr[i][j]
			if sum >= limit {
				result = append(result, arr[i]) //if the sum is => limit, then append to the returned result the row of the array (the first [])
			}
        }
        // Store the sum of the current row

    }
	return result
}