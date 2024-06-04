package sprint

func GetLastRune(s string) rune {
	last  := s[len(s)-1:] //takes out the last string
	runeValue := []rune(last)[0]
	return runeValue
}