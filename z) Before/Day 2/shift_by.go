package sprint

func ShiftBy(r rune, step int) rune {
	NewP := (int(r)-'a'+step)%26
	if NewP < 0 {
		NewP +=26
	}
	return rune(NewP+'a')
}

// int(r): Converts the rune r to its integer (Unicode) representation.
// -'a': Subtracts the integer value of 'a' to normalize the character to a 0-based index. For example, 'a' becomes 0, 'b' becomes 1, and so on.
// +step: Adds the shift step to the normalized value.
// %26: Applies the modulo operation to wrap around within the 26 letters of the alphabet. This ensures that the result stays within the range of 0 to 25.

// If NewP is negative after the modulo operation, adding 26 adjusts it to be within the valid range.

// NewP+'a': Converts the 0-based index back to the corresponding lowercase letter by adding the integer value of 'a'.
// rune(): Converts the integer value back to a rune (character) to be returned.

// 	// Calculate the base position of 'a' which is 97 in ASCII
// 	base := int('a')

// 	// Calculate the new position with wrapping
// 	newPosition := (int(r) - base + step) % 26

// 	// Adjust if the newPosition is negative (for negative steps)
// 	if newPosition < 0 {
// 		newPosition += 26
// 	}

// 	// Return the shifted character as a rune
// 	return rune(base + newPosition)
// }
// func ShiftBy(r rune, step int) rune {
// 	s := int(r)
// 	if s >= 'a' && s <= 'z' {
// 		s = ((s-'a'+step)%26 + 'a')
// 	}
// 	return rune(s)
// }

//r = the things we want to shift. Rune = int32
//step = the number to shift, + or -
//rune = the return TYPE of function, the shifted character itself
//s = we convert the rune "r" into an int, in order to do some arithmetics on it
//l5 = if between A & Z
//l6 = convert "s" to a number between 0 and 25 (a=0). If s is "c" (2) and step is "+1" then the total, s-a+step = 3
// % = IF the sum exceeds 25 (z) then go back to 1
// +26 = handles if step is negative. If the total is -3, adding 26 gives us 23.
// % 26 again = always makes sure that even when adding 26, we stay within 0 and 25.
// +a = converts the zero-based index into a letter
