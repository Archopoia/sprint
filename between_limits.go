package sprint


// BetweenLimits function to find letters between two rune limits

func BetweenLimits(from, to rune) string {
	var result string
	if from > to {
		from, to = to, from
		} // invert to and from if from > to

		for i := from + 1; i < to; i++ {
			result += string(i)
		}
	return result
}
