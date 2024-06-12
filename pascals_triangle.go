package sprint


func PascalsTriangle(n int) [][]int {
    triangle := [][]int{}

    for i := 0; i < n; i++ {
        row := []int{1}
        for j := 1; j < i; j++ {
            row = append(row, triangle[i-1][j-1] + triangle[i-1][j])
        }
        row = append(row, 1)
        triangle = append(triangle, row)
    }

    return triangle
}