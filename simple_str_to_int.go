package sprint

func SimpleStrToInt(s string) int {
	var result int
	for i := 0; i < len(s); i++ {
		// Ensure the character is a digit
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		// Convert character to its numeric value and accumulate
		result = result*10 + int(s[i]-'0')
	}
	return result
}