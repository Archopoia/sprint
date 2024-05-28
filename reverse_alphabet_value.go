package sprint

func ReverseAlphabetValue(ch rune) rune {
	s := int(ch)
	if s >= 'a' && s <= 'z' {
		// Calculate the reversed alphabet position
		s = 'z' - (s - 'a')
		// If the result is negative, multiply by -1
		if s < 'a' {
			s = 'a' + ('a' - s - 1)
		}
	}
	return rune(s)
}

//r = the things we want to shift. Rune = int32
//step = the number to shift, + or -
//rune = the return TYPE of function, the shifted character itself
//s = we convert the rune "r" into an int, in order to do some arithmetics on it
//l5 = if between A & Z
//l6 = convert "s" to a number between 0 and 25 (a=0). If s is "c" (2) and step is "+1" then the total, s-a+step = 3
// % = IF the sum exceeds 25 (z) then go back to 1
// +26 = handles if step is negative. If the total is -3, adding 26 gives us 23.
// % 26 again = always makes sure that even when adding 26, we stay within 0 and 25.
// +a = converts the zero-based index into a letter
