package sprint

func IsNumeric(s string) bool {
	for _, r := range s { // iterate through each rune in the string
		if r < '0' || r > '9' { // check if the rune is not a numeric character
			return false
		}
	}
	return true
}