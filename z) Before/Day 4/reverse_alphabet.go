package sprint

func ReverseAlphabet(step int) string {
    var reverse []rune
    if step <= 0 {
        step = 1
    }
    for i := 'z'; i >= 'a'; i -= rune(step) {
        reverse = append(reverse, i)
    }
    return string(reverse)
}

// for i := 'z'; i >= 'a'; i -= rune(step) { ... }
// This loop initializes i to the rune value of 'z' (which is 122 in ASCII) and decrements i by the value of step (converted to a rune) in each iteration. The loop continues as long as i is greater than or equal to the rune value of 'a' (which is 97 in ASCII).

// reverse = append(reverse, i)
// This appends the current value of i to the reverse slice.
// Returning a String:

// This converts the slice of runes reverse into a string and returns it.

// 	alphabet := "zyxwvutsrqponmlkjihgfedcba"
// 	result := ""
// 	if step < 1 {
// 		step = 1
// 	}
// 	for i := 1; i <= 26; i += step {
// 		if i > 0 && i <= len(alphabet) {
// 			letter := string(alphabet[i-1])
// 			result += letter
// 		}
// 	}
// 	return result
// }
