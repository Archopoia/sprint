package sprint

func TransposeMatrix(matrix [][]int) [][]int {
    var transposed [][]int
    for i := 0; i < len(matrix); i++ {
        var row []int
        for j := 0; j < len(matrix[i]); j++ {
            row = append(row, matrix[j][i])
        }
        transposed = append(transposed, row)
    }
    return transposed
}
