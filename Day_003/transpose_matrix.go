package sprint
func TransposeMatrix(matrix [][]int) [][]int {
    rows := len(matrix)
    cols := len(matrix[0])
    transposed := make([][]int, cols)

    for i := 0; i < cols; i++ {
        transposed[i] = make([]int, rows)
        for j := 0; j < rows; j++ {
            transposed[i][j] = matrix[j][i]
        }
    }

    return transposed
}