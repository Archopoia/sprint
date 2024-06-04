package sprint

// ToCapitalCase function capitalizes the first letter of each word while converting the rest of the word to lowercase.
func ToCapitalCase(s string) string {
	var result string
	wordStart := true // Start of a new word

	for _, r := range s {
		// Check if the character is alphanumeric
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') { //important, you can put these in parenthesis (obviously)
			if wordStart { //"is true"
				// If it's the start of a new word, capitalize the letter if it's lowercase
				if r >= 'a' && r <= 'z' {
					result += string(r - ('a' - 'A')) // Convert to uppercase
				} else {
					result += string(r) // Keep it as is if it's already uppercase or a digit
				}
				wordStart = false // Set flag to false after processing the first character of the word
			} else {
				// If it's not the start of a new word, convert to lowercase if it's uppercase
				if r >= 'A' && r <= 'Z' {
					result += string(r + ('a' - 'A')) // Convert to lowercase
				} else {
					result += string(r) // Keep it as is if it's already lowercase or a digit
				}
			}
		} else {
			// If the character is not alphanumeric, append it as is and reset the word start flag
			result += string(r)
			wordStart = true // Set flag to true to indicate the next alphanumeric character starts a new word
		}
	}

	return result
}
