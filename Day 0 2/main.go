package main

import (
	"fmt"
)


func SubstrIndex(s string, toFind string) int {
	lenS := len(s)
	lenToFind := len(toFind)

	if lenToFind == 0 {
		return 0 // Empty substring is considered to be found at the beginning
	}
	if lenToFind > lenS {
		return -1 // If the substring is longer than the string, it cannot be found
	}

	for i := 0; i <= lenS-lenToFind; i++ {
		if s[i:i+lenToFind] == toFind {
			return i
		}
	}
	return -1 // If the substring is not found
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