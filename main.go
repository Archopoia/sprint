package main

import (
	"fmt"
)

//2D array = rows & columns [2][3] = [1,2,3][1,2,3]
func FilterBySum(arr [][]int, limit int) [][]int {
	result := [][]int

    // Iterate over the rows
    for i := 0; i < len(arr); i++ {
        sum := 0
        // Iterate over the columns
        for j := 0; j < len(arr[i]); j++ {
            sum += arr[i][j]
			if sum >= limit {
				result = append(result, sum)
			}
        }
        // Store the sum of the current row

    }
	return result
}



func main() {
	fmt.Println(FilterBySum([][]int{{1, 2, 3}, {2, 3, 4}, {3, 4, 5}}, 9))

}

// rune to string:
// runeValue := 'A'
// stringValue := string(runeValue)

// string to rune:
// stringValue := "A"
// runeValue := []rune(stringValue)[0]

// int to rune:
// intValue := 65
// runeValue := rune(intValue)

// rune to int:
// runeValue := 'A'
// intValue := int(runeValue)