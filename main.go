package main

import (
	"fmt"
)

func Pairs() {
	for num1 := 0; num1 <= 9; num1++ {
		for num2 := 0; num2 <= 9; num2++ {
			if num1 != num2 {
				fmt.Print(num1, num2, " ")
			}
		}
	}
}





func main() {

	Pairs()
	// Call AlphabetMastery and print the result.
	fmt.Println("1:", Pairs())


}