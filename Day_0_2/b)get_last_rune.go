package sprint

func GetLastRune(s string) rune {
//takes out the last string. "[len(s)-1:]" is like [0]
	runeValue := []rune(s[len(s)-1:])[0]
	return runeValue
}