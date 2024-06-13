package sprint

func LongestCommonSubstr(str1, str2 string) string {
	var lcs string // Variable to store the longest common substring

	// Iterate through each character in str1
	for i := 0; i < len(str1); i++ {
		// Iterate through each character in str2
		for j := 0; j < len(str2); j++ {
			k := 0 // Initialize a counter for the length of the current common substring

			// Continue as long as characters match and we stay within the bounds of both strings
			for i+k < len(str1) && j+k < len(str2) && str1[i+k] == str2[j+k] {
				k++ // Increment the counter for the length of the common substring
			}

			// If the current common substring is longer than the previously found one, update lcs
			if k > len(lcs) {
				lcs = str1[i : i+k] // Update lcs with the new longest common substring
			}
		}
	}

	return lcs // Return the longest common substring
}