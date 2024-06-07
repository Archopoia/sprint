package sprint

func StrSplitBy(s, sep string) []string {
	var finalArray []string
	currentWord := ""
	skip := 0 // To skip over the separator length in the range loop

	for i, ch := range s {
		switch {

		case skip > 0:
			skip--
			//If skip is greater than 0, it decrements skip and skips the current character by not processing it further. This effectively skips over the length of the separator when a match is found.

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




// func StrSplitBy(s, sep string) []string {
// 		if s == "" {
// 		return []string{}
// 	}
// 	var finalArray []string
// 	// sepLen := len(sep) // Length of the separator.
// 	currentWord := 0 //Start index of the current word.

// 	for i := 0; i <= len(s)-len(sep); i++ { //Loop through the string, stopping early enough to check for the separator.
// 		if s[i:i+len(sep)] == sep { // If the separator is found, append the current word and reset the currentWord index. Think of it as [from 2 : to 4 is there "sep"?]
// 			finalArray = append(finalArray, s[currentWord:i]) // append everything before "i", the current index, and therefore append the "word" itself.
// 			currentWord = i + len(sep) // now the currentWord will start at the next word+len(sep). that is after everything we just found and appended.
// 			i += len(sep) - 1 // make so that the loop will skip over the separator's length.
// 		}
// 	}
// 	// Append the last word after the loop
// 	if currentWord <= len(s) { // checks IF there is anything left to append as the loop has finished
// 		finalArray = append(finalArray, s[currentWord:]) //from the last index to the end
// 	}

// 	return finalArray
// }


