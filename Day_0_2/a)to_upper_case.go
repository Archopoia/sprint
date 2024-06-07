package sprint

func ToUpperCase(s string) string {
	var result string
	for _, v := range s {
		if v >= 'a' && v <= 'z' {
			result += string(v - 32) // Turn it into uppercase
		} else {
			result += string(v)
		}
	}
	return result
}

//This function works by iterating through each character (rune) in the input string. If a character is a lowercase letter (between 'a' and 'z'), it converts it to its uppercase equivalent by subtracting the difference between 'a' and 'A'. Otherwise, it appends the character as is to the result string.