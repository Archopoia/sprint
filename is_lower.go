package sprint

func IsLower(s string) bool {
 var result bool
	for _, r := range s { //translate the whole string into runes.
	if r > 96 && r <= 'z' {
		result =true
	} else {
		result =false
	}
}
return result
}
