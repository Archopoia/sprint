package sprint

// func SplitWhitespaces(s string) []string {
// 	var words []string // Declare a slice to hold the words
// 	wordStart := 0 // Initialize the starting index of a word

// 	// Iterate over each character in the input string
// 	for i, char := range s { // `i` is the index, `char` is the character at that index. //i is the index wihtin the array (nr 0, 1, 2, 3, etc.). char is what it represents (nr0=4, nr1=10, etc.). IF you DO NOT want to use I as it may have to be declared, use _ instead, i.e. if you do not care about the index put _. You could also use _ for char.
// 		// Check if the character is a space, tab, or newline (i.e., a word separator)
// 		if char == ' ' || char == '\t' || char == '\n' {
// 			// If there are characters between wordStart and the current index `i`
// 			if i > wordStart {
// 				// Add the substring from wordStart to the current index `i` to the words slice
// 				words = append(words, s[wordStart:i])
// 			}
// 			// Move wordStart to the character after the current separator
// 			wordStart = i + 1
// 		}
// 	}

// 	// After the loop, check if there is a remaining word after the last separator
// 	if wordStart < len(s) {
// 		// Add the substring from wordStart to the end of the string to the words slice
// 		words = append(words, s[wordStart:])
// 	}

// 	// Return the slice containing all extracted words
// 	return words
// }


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


// Iteration over characters:

// ch = 'h': currentWord = "h"
// ch = 'e': currentWord = "he"
// ch = 'l': currentWord = "hel"
// ch = 'l': currentWord = "hell"
// ch = 'o': currentWord = "hello"
// ch = ' ': Append "hello" to finalArray, reset currentWord
// finalArray = ["hello"]
// currentWord = ""
// ch = 'w': currentWord = "w"
// ch = 'o': currentWord = "wo"
// ch = 'r': currentWord = "wor"
// ch = 'l': currentWord = "worl"
// ch = 'd': currentWord = "world"
// ch = '\t': Append "world" to finalArray, reset currentWord
// finalArray = ["hello", "world"]
// currentWord = ""


