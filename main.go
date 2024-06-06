package main

import (
	"fmt"
)



func StrSplitBy(s, sep string) []string {
	var finalArray []string
	currentWord := ""
	skip := 0 // To skip over the separator length in the range loop

	for i, ch := range s {
		switch {

		case skip > 0:
			skip--

		// Check if the substring from current index matches the separator
		case i+len(sep) <= len(s) && s[i:i+len(sep)] == sep:
			finalArray = append(finalArray, currentWord) // Append the current word to the final array
			currentWord = "" // Reset the current word to start a new one
			skip = len(sep) - 1 // Set skip to length of separator - 1 because range loop will increment by 1

		default:
			currentWord += string(ch) // Add the current character to the current word
		}
	}

	// Append the last word after the loop
	if currentWord != "" {
		finalArray = append(finalArray, currentWord) // Append the last word to the final array
	}

	if s == "" {
		return []string{}
	}

	return finalArray
}

func main() {
	s := "HelloHAhowHAareHAyou?"
	fmt.Println(StrSplitBy(s, "HA"))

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