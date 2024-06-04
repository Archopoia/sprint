package main

import (
	"fmt"
)


func SplitWhitespaces(s string) []string {
	var words []string
	wordStart := 0

	for i, ch := range s {
		if ch == ' ' || ch == '\t' || ch == '\n' {
			if i > wordStart {
				words = append(words, s[wordStart:i])
			}
			wordStart = i + 1
		}
	}

	// Add the last word (if any)
	if wordStart < len(s) {
		words = append(words, s[wordStart:])
	}

	return words
}


func main() {
	fmt.Println(SplitWhitespaces("Hello how are you?"))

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