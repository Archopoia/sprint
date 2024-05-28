package sprint

func ShiftBy(r rune, step int) rune {
	s := int(r) + step
	if s > 'z' {
		return rune(s - 26)
	} else if s < 'a' {
		return rune(s + 26)
	}
	return rune(s)
}
