package sprint

// SubstrIndex finds the index of the first occurrence of toFind in s.
// If toFind is not present in s, the function returns -1.
func SubstrIndex(s string, toFind string) int {
	// Loop through s up to the point where the remaining substring is at least as long as toFind
	for i := 0; i <= len(s)-len(toFind); i++ {
		// Check if the substring of s starting from index i with length equal to toFind matches toFind
		if s[i:i+len(toFind)] == toFind {
			// If a match is found, return the current index i
			return i
		}
	}
	return -1
}