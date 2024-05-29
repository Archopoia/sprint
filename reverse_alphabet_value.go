package sprint

func ReverseAlphabetValue(ch rune) rune {
	s := int(ch)
	if s >= 'a' && s <= 'z' {
		// Calculate the reversed alphabet position for lowercase letters
		s = 'z' - (s - 'a')
	} else if s >= 'A' && s <= 'Z' {
		// Calculate the reversed alphabet position for uppercase letters
		s = 'Z' - (s - 'A')
	}
	return rune(s)
}

//r = the things we want to shift. Rune = int32
//step = the number to shift, + or -
//rune = the return TYPE of function, the shifted character itself
//s = we convert the rune "r" into an int, in order to do some arithmetics on it
//l5 = if between A & Z
//l7 = 25 - X - 0. I wanted to do *-1 instead. But remember ACII is more 65 to 90 and 97 and 122.
