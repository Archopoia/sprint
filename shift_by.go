package sprint

func ShiftBy(r rune, step int) rune {
	s := int(r)
	if s >= 'a' && s <= 'z' {
		s = ((s-'a'+step)%26+26)%26 + 'a'
	}
	return rune(s)
}
