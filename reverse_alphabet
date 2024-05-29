package sprint

func ReverseAlphabet(step int) string {
	alphabet := "zyxwvutsrqponmlkjihgfedcba"
	result := ""
	if step < 1 {
		step = 1
	}
	for i := 1; i <= 26; i += step {
		if i > 0 && i <= len(alphabet) {
			letter := string(alphabet[i-1])
			result += letter
		}
	}
	return result
}
