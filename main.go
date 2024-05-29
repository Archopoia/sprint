package main

import (
	"fmt"
)

func FindDividend(from, to, divisor int) int {
	for i := from; i < to; i++ {
		if i % divisor == 0 {
			return i
		}
	}
	return -1
}

// func FindDividend(from, to, divisor int) int {

// 	result := 0
// 	for i := from; i < to; i++ {
// 		if i % divisor == 0 {
// 			result = i
// 		} else {
// 			result = -1

// 		}
// 	}

// 	return result
// }



func main() {
	// Call AlphabetMastery and print the result.
	fmt.Println("1:", FindDividend(5, 17, 4))
	fmt.Println("1:", FindDividend(10, 18, 9))
	fmt.Println("1:", FindDividend(-90, 743, 14))
	fmt.Println("1:", FindDividend(-14, -137, 67))
	fmt.Println("1:", FindDividend(-14, -137, 67))


}