package sprint

// Create a Go function that takes a slice of strings and a separator string as its parameters. The function should return a new string by concatenating all the strings in the slice, with each string separated by the provided separator.
func StrConcatWith(strs []string, sep string) string {
    if len(strs) == 0 {
        return ""
    }
    result := strs[0]

    for i := 1; i < len(strs); i++ {
        result += sep + strs[i]
    }

    return result
}