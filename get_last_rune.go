package sprint

func GetLastRune(s string) rune {
	last  := s[len(s)-1:] //takes out the last string. "[len(s)-1:]" is like [0]
	runeValue := []rune(last)[0]
	return runeValue
}