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
						fmt.Printf("1 Adding '%c' to result, current result: %s\n", i, result)

		}

	} else {
		for i := from + 1; i < to; i++ {
			result += string(i)
						fmt.Printf("2 Adding '%c' to result, current result: %s\n", i, result)

		}
	}
	return result
}


// func main() {


// 	fmt.Println("Inverted:", BetweenLimits('F', 'A'))
// 	fmt.Println("Normal:", BetweenLimits('a', 'f'))
// }
