package main

import (
	"fmt"
)


func StrSplitBy(s, sep string) []string {
	var words []string
	sepLen := len(sep) // Length of the separator.
	wordStart := 0 //Start index of the current word.

	for i := 0; i <= len(s)-sepLen; i++ { //Loop through the string, stopping early enough to check for the separator.
		if s[i:i+sepLen] == sep { // If the separator is found, append the current word and reset the wordStart index. Think of it as [from 2 : to 4 is there "sep"?]
			words = append(words, s[wordStart:i]) // append everything before "i", the current index, and therefore append the "word" itself.
			wordStart = i + sepLen // now the wordstart will start at the next words+seplenght. that is after everything we just found and appended.
			i += sepLen - 1 // make so that the loop will skip over the separator's length.
		}
	}
	// Append the last word after the loop
	if wordStart <= len(s) { // checks IF there is anything left to append as the loop has finished
		words = append(words, s[wordStart:]) //from the last index to the end
	}

	return words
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