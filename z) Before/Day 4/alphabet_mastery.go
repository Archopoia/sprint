package sprint

func AlphabetMastery(n int) string {
    var letter []rune
    for i := 'a'; i < 'a'+rune(n); i++ {
        letter = append(letter, i)
    }
    return string(letter)
}

// var letter []rune: This line declares a variable letter which is a slice of rune. In Go, a rune is an alias for int32 and is used to represent a Unicode code point. This allows the function to handle characters beyond the basic ASCII set.

// for i = 'a'; i < 'a'+rune(n); i++ {: This is a for loop that initializes i with the Unicode code point of 'a' (which is 97). The loop continues as long as i is less than 'a' plus rune(n), incrementing i with each iteration.

// letter = append(letter, i): Within each iteration of the loop, the current value of i (a rune) is appended to the letter slice.

// return string(letter): After the loop completes, the function converts the letter slice of rune to a string and returns it.

// Example 1: AlphabetMastery(5)
// n = 5
// The loop will run from 'a' (97) to 'a'+5 (102), i.e., from 'a' to 'e'.
// i = 'a' (97): letter = ['a']
// i = 'b' (98): letter = ['a', 'b']
// i = 'c' (99): letter = ['a', 'b', 'c']
// i = 'd' (100): letter = ['a', 'b', 'c', 'd']
// i = 'e' (101): letter = ['a', 'b', 'c', 'd', 'e']
// Finally, the letter slice is converted to a string and returned: "abcde".

// func AlphabetMastery(n int) string {
// 	alphabet := "abcdefghijklmnopqrstuvwxyz"
// 	result := ""
// 	for i := 1; i <= n; i++ {
// 		if i > 0 && i <= len(alphabet) {
// 			letter := string(alphabet[i-1])
// 			result += letter
// 		}
// 	}
// 	return result
// }

// var sum string
// if n > 26 { n=26 }
// for i :=; i < n+97; i++ {
// 	sum += string(rune(i))
// }
// return sum
