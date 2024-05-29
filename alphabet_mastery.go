package sprint

func AlphabetMastery(n int) string {
	alphabet := "abcdefghijklmnopqrstuvwxyz"
	result := ""
	for i := 1; i <= n; i++ {
		if i > 0 && i <= len(alphabet) {
			letter := string(alphabet[i-1])
			result += letter
		}
	}
	return result
}