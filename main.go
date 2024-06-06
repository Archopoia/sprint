package main

import (
	"fmt"
)



func SplitWhitespaces(s string) []string {
var finalArray []string
var currentWord string

	for _, ch := range s {
		switch ch {
			case ' ', '\n', '\t':
				finalArray = append(finalArray, currentWord)
				currentWord = ""
			default:
				currentWord += string(ch)
		}
	}
	// Handling the final word
	if currentWord != "" {
	finalArray = append(finalArray, currentWord)
	}

	return finalArray
}


func main() {

	fmt.Println(SplitWhitespaces("Hello! How are you? How+are+things+4you?"))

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