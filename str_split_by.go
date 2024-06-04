package sprint

func StrSplitBy(s, sep string) []string {
	var result []string
	for i, char := range s {
		if string(char) == sep {
            result = append(result, s[:i])
            s = s[i+1:]
        }
	}
	result = append(result, s)
	return result
}