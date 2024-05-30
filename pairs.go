package sprint

import (
	"fmt"
)

func Pairs(n int) string {
	first := true

	for num1 := 0; num1 <= 99; num1++ {
		for num2 := num1 + 1; num2 <= 99; num2++ {
			if !first {
				fmt.Print(", ") // if it's not the first pair, print a comma
			}
			fmt.Printf("%02d %02d", num1, num2)
			first = false
		}
	}
}
