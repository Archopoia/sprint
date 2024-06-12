package sprint

import (
	"strings"
)

// Function to check if two strings are anagrams (with mistakes)
func AreAnagrams(str1, str2 string) bool {
	// Convert both strings to lowercase and remove spaces
	str1 = strings.Replace(str1, " ", "", -1)
	str2 = strings.Replace(str2, " ", "", -1)

	// Convert both strings to lowercase
	str1 = strings.ToLower(str1)
	str2 = strings.ToLower(str2)

	// Check if the lengths are the same
	if len(str1) != len(str2) {
		return false
	}

	// Check if sorted characters of both strings are the same
	return sort.StringsAreSorted([]string{str1}) && sort.StringsAreSorted([]string{str2})
}