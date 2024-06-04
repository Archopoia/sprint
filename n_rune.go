package sprint

func NRune(s string, i int) rune {
	[]a := append(s[:i], s[i+1:]...)
	runeValue := []rune(a)[0]
	return runeValue
}