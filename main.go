package main

import (
	"fmt"
)

func CountDivisible(from, to, step, divisor int) int {
var elements []int
	result := 0
	if step <= 0 && divisor == 0 {
		result = 0
	} else {
		for i := from; i < to; i += step {
			elements = append(elements, i)
		}
		// return elements % divisor == 0
	}

	return result
}





func main() {
	// Call AlphabetMastery and print the result.
	fmt.Println("1:", CountDivisible(5, 17, 2, 3))


}