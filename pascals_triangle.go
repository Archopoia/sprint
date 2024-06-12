package sprint


func PascalsTriangle(n int) [][]int {
    // Initialize a slice of slices to store the rows of Pascal's triangle
    triangle := make([][]int, n)

    for i := 0; i < n; i++ {
        // Initialize each row with the appropriate length (i+1)
        triangle[i] = make([]int, i+1)
        // The first and last elements of each row are always 1
        triangle[i][0], triangle[i][i] = 1, 1

        // Compute the intermediate values using the sum of the two elements above
        for j := 1; j < i; j++ {
            triangle[i][j] = triangle[i-1][j-1] + triangle[i-1][j]
        }
    }

    return triangle
}
