package main

import (
	"fmt"
)

func NRune(s string, i int) rune {

	runeValue := []rune(s)[i]
	return runeValue
}



func main() {
	fmt.Println(NRune("abcde", 3))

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