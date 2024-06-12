package sprint

func IsPalindrome(s string) bool {
	// Initialize two pointers, one at the beginning and one at the end of the string
	left, right := 0, len(s)-1

	// Iterate until the pointers meet in the middle
	for left < right {
		// If characters at the current pointers do not match, return false
		if s[left] != s[right] {
			return false
		}
		// Move the left pointer to the right
		left++
		// Move the right pointer to the left
		right--
	}
	// If all characters match, return true
	return true
}