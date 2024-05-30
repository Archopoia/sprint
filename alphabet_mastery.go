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

// var sum string
// if n > 26 { n=26 }
// for i :=; i < n+97; i++ {
// 	sum += string(rune(i))
// }
// return sum
