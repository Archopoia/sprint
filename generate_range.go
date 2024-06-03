package sprint

func GenerateRange(min, max int) []int {
    // Initialize the result slice
    var result []int

    // Check if min is greater than or equal to max
    if min >= max {
        return nil
    }

    // Iterate from min to max and append to result slice
    for i := min; i < max; i++ {
        result = append(result, i)
    }

    return result
}

// func main() {
//     fmt.Println(GenerateRange(1, 10)) // Output: [1 2 3 4 5 6 7 8 9]
//     fmt.Println(GenerateRange(5, 5))  // Output: []
//     fmt.Println(GenerateRange(10, 5)) // Output: <nil>
// }