package main

import (
	"fmt"
)

func StrReverse(s string) string {
	// Function to invert the input string
	runes := []rune(s)
	// Convert the string to a slice of runes
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		// Swap the runes at the beginning and end, moving towards the center
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
	// Convert the runes back to a string and return
}


func main() {
	fmt.Println(StrLength("Hello World!"))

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