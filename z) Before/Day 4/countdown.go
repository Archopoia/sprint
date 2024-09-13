package sprint



func Countdown(n int) string {
	var endStr string
	for ; n > 0; n -= 2 {
		if n > 0 {
			nowRune := rune('0' + n)
			endStr += string(nowRune)
		}
	}
	endStr += "0!"
	return endStr
}

// for ; n > 0; n -= 2: This loop runs as long as n is greater than 0, decrementing n by 2 after each iteration. The semicolon syntax here shows that the initialization statement is omitted (it would normally be something like i := 0).

// Rune Conversion and String Concatenation
// nowRune := rune('0' + n): This converts the current value of n to a corresponding Unicode code point (rune). Adding n to '0' shifts the rune to the corresponding character. For example, if n = 5, then '0' + 5 results in the rune for '5'.
// endStr += string(nowRune): Converts the rune to a string and appends it to endStr.

// Appending Final String
// endStr += "0!": Appends the string "0!" to endStr after the loop completes.

// Return Statement
// return endStr: Returns the accumulated string endStr.

// 	if n < 0 || n > 9 {
// 		return ""
// 	}

// 	result := ""
// 	for i := n; i >= 0; i -= 2 {
// 		if i == 0 {
// 			result += intToString(i) + "!"
// 		} else {
// 			if i-2 >= 0 {
// 				result += intToString(i) + ", "
// 			} else {
// 				result += intToString(i) + ", 0!"
// 			}
// 		}
// 	}
// 	return result
// }

// func intToString(n int) string {
// 	switch n {
// 	case 0:
// 		return "0"
// 	case 1:
// 		return "1"
// 	case 2:
// 		return "2"
// 	case 3:
// 		return "3"
// 	case 4:
// 		return "4"
// 	case 5:
// 		return "5"
// 	case 6:
// 		return "6"
// 	case 7:
// 		return "7"
// 	case 8:
// 		return "8"
// 	case 9:
// 		return "9"
// 	case 10:
// 		return "10" // ex: 10, 8, 6, 4, 2, 0
// 	default:
// 		return ""
// 	}
// }
// //instead you could JUST list all the countdonw