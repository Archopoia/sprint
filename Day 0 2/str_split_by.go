package sprint

func StrSplitBy(s, sep string) []string {
		if s == "" {
		return []string{}
	}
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