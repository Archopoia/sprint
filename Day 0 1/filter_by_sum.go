package sprint

//2D array = rows & columns [2][3] = [1,2,3][1,2,3]
func FilterBySum(arr [][]int, limit int) [][]int {
    result := [][]int{}

    // Iterate over the rows
    for i := 0; i < len(arr); i++ {
        sum := 0
        // Iterate over the columns
        for j := 0; j < len(arr[i]); j++ {
            sum += arr[i][j] //ajoute tous les éléments J de l'array I
        }
        // Check if the sum of the current row meets the limit
        if sum >= limit {
            result = append(result, arr[i]) // Append the entire row to the result
        }
    }
    return result
}