package sprint


// IsLower returns true if the string contains only lowercase letters
func IsLower(s string) bool {
	result := true
	for _, v := range s {
		if v >= 'a' && v <= 'z' {
		} else {
			result = false
		}
	}
	return result
}


func IsNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func IsUpper(s string) bool {
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func IsAlphanumeric(s string) bool {
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') {
			return false
		}
	}
	return true
}

// ArrAny returns true if at least one element in the slice, when passed through the function f, returns true
func ArrAny(f func(string) bool, a []string) bool {
	for _, v := range a {
		if f(v) {
			return true
		}
	}
	return false
}