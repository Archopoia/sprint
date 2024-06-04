package sprint

func IsLower(s string) bool {
 var result bool
	for _, r := range s { //translate the whole string into runes
	if r >= 98 && r <= 'z' {//could replace a/z with 98/123 and it works. If I put 'a' it didn't
		result =true
	} else {
		result =false
	}
}
return result
}
