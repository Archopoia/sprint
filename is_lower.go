package sprint

func IsLower(s string) bool {
 var result bool
	for _, r := range s { //translate the whole string into runes
	if r >= 'a' && r <= 'z' {//could replace a/z with 98/123 and it works.
		result =true
	} else {
		result =false
	}
}
return result
}
