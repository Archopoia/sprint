package sprint

func NRune(s string, i int) rune {
	picked = append(s[:i], s[i:]...)
	runeValue := []rune(picked)[0]
	return runeValue
}