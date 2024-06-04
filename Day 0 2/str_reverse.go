package sprint

func StrReverse(s string) string {
	// Function to invert the input string
	runes := []rune(s)
	// Convert the string to a slice of runes
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		// Swap the runes at the beginning and end, moving towards the center
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
	// Convert the runes back to a string and return
}
