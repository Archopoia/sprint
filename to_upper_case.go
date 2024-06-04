package sprint

func ToUpperCase(s string) string {
	var result string
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			result += string(r - ('a' - 'A'))
		} else {
			result += string(r)
		}
	}
	return result
}