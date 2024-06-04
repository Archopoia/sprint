package sprint

func StrConcatWith(strs []string, sep string) string {
	if len(strs) == 0 { //if empty return empty
		return ""
	}

	result := strs[0] //first slice
	for _, str := range strs[1:] { //iterates through remaining strings of the slice "1: = +1 string", adding the separator to each slice
		result += sep + str
	}
	return result
}