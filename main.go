package main

import (
	"fmt"
)



func SplitWhitespaces(s string) []string {
    var finalArray []string	// This will hold the final list of words
    var currentWord string	// This is a temporary variable to build the current word

    // Loop through each character in the input string 's'
    for _, ch := range s {
        // Use a switch statement to determine what to do with the current character 'ch'
        switch ch {
        case ' ', '\n', '\t':
            finalArray = append(finalArray, currentWord) // Append the current word to the final array
            currentWord = ""	// Reset the current word to start a new one
        default:
            currentWord += string(ch) // If 'ch' is not a whitespace, add it to the current word
        }
    }

    // After the loop, check if there's any remaining word to add
    if currentWord != "" {
        finalArray = append(finalArray, currentWord)  // Append the last word to the final array
    }

    return finalArray    // Return the final array of words
}

func main() {
	fmt.Println(SplitWhitespaces("Hello world you are my dream!"))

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