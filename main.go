package main

import (
	"fmt"
)


func BetweenLimits(from, to rune) string {
	var result string
	if from > to {
		from, to = to, from
		}

		for i := from + 1; i < to; i++ {
			result += string(i)
			fmt.Printf("2 Adding '%c' to result, current result: %s\n", i, result)
		}
	return result
}


func main() {


	fmt.Println("normal:", BetweenLimits('f', 'j'))
	fmt.Println("inverted:", BetweenLimits('j', 'f'))
}
