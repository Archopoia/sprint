package main

import (
	"fmt"
)


func SubstrIndex(s string, toFind string) int {
	sum := 0
	charToFind := rune(toFind[])
	for i, char := range s {
		if char	== charToFind {
			sum += int(i)
		}
	}
	return sum
}


func main() {

	fmt.Println(SubstrIndex("Hello!", "l"))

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