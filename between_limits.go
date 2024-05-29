package sprint

// import (
// 	"fmt"
// )

// BetweenLimits function to find letters between two rune limits

func BetweenLimits(from, to rune) string {
	var result string
	if from > to {
		for i := from - 1; i > to; i-- {
			result += string(i)
		}
	} else {
		for i := from + 1; i < to; i++ {
			result += string(i)
		}
	}
	return result
}


//l8, i is > from (from+1), then the loop stops if i is > to, i increase by 1 at each iteration starting from+1 to-1
//for loops are Initialization | Condition | Post statement

// func main() {
// 	from := 'a'
// 	to := 'f'
// 	result := BetweenLimits(from, to)
// 	fmt.Println(result) // Output: bcde

// 	// Additional test cases
// 	fmt.Println(BetweenLimits('F', 'A')) // Output: BCDE
// 	fmt.Println(BetweenLimits('m', 'r')) // Output: nopq
// }
