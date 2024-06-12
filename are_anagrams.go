package sprint

import (
	"sort"
	"strings"
)

// Function to check if two strings are anagrams (improved version)
func AreAnagrams(str1, str2 string) bool {
	// Convert both strings to lowercase and remove spaces
	str1 = strings.ToLower(strings.Replace(str1, " ", "", -1))
	str2 = strings.ToLower(strings.Replace(str2, " ", "", -1))

	// Check if the lengths are the same
	if len(str1) != len(str2) {
		return false
	}

	// Sort the characters of both strings
	sortedStr1 := strings.Split(str1, "")
	sortedStr2 := strings.Split(str2, "")
	sort.Strings(sortedStr1)
	sort.Strings(sortedStr2)

	// Check if sorted characters of both strings are the same
	return strings.Join(sortedStr1, "") == strings.Join(sortedStr2, "")
}