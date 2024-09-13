package main
import "math"
import "fmt"

// Instructions
// Create a function named Abacus that takes two integer (int) values as parameters: a, the dividend, and b, the divisor. The function should return the result of integer division.

func Abacus(a int, b int) int {
	return a/b
}

// Instructions
// Write a function that takes three float32 values as input and returns their mean as a float32 value.

func Mean(a, b, c float32) float32 {
	return (a+b+c)/3
}

// Instructions
// Write a function that accepts a float64 value, rounds it to the nearest integer, and then returns the result as an int.

func Casting(n float64) int {
	rounded := math.Round(n)
	return int(rounded)
}

// Instructions
// Create a Go function that takes a single lowercase letter as a rune and an int 'step'. The function should shift the letter in the alphabet by the specified 'step' value, and return the resulting letter. For example, if you shift 'a' by 4 steps, it should become 'e'. Remember to handle looping back to the start of the alphabet if needed.
// Only lower case characters are tested.

func ShiftBy(r rune, step int) rune {
	NewP := (int(r)-'a'+step)%26
	if NewP < 0 {
		NewP += 26
	}
	return rune(NewP+'a')
}

// Instructions
// Create a function that takes two strings and a delimiter. The function should combine the two strings, placing the delimiter between them, and return the combined result as a single string.

func StrConcat(s1, s2, delim string) string {
	return s1 + delim + s2
}

// Instructions
// Write a Go function that takes a lowercase letter rune ('a'-'z') as input and returns its reverse letter in the Latin alphabet as a rune integer value. For example, 'a' should be transformed to 'z', 'y' should become 'b', and so on. The function should maintain the case of the input letter.

func ReverseAlphabetValue(ch rune) rune {
	return 'z' - ch + 'a'
}

// Instructions
// Create a Go function that takes an integer as input and returns a boolean value (true or false) to indicate whether the input integer is negative or not.

func IsNegative(n int) bool {
	return n < 0
}

// Instructions
// Write a Go function that takes an integer and a float as input and returns a string. The function should compare the integer to the float and return one of the following: Integer if the integer is larger, Float if the float is larger, or Same if they are equal.

func IntVsFloat(i int, f float32) string {
	if float32(i) > f {
		return "Integer"
	} else if float32(i) < f {
		return "Float"
	} else {
		return "Same"
	}
}

// Instructions
// While if or if-else statements are very useful, sometimes they are a little uncomfortable. switch statement is very useful if one needs to perform more checks for a value or if there are multiple cases for one check.
// In this task you need to make a function that takes a string, that can contain a month name. If a month name is given, the season has to be returned. Otherwise return "invalid input: " with the input appended to it.
// Months:

// winter: jan, feb, dec
// spring: mar, apr, may
// summer: jun, jul, aug
// autumn: sep, oct, nov
func Season(month string) string {
	switch month {
	case "jan", "feb", "dec":
		return "winter"
	case "mar", "apr", "may":
		return "spring"
	case "jun", "jul", "aug":
		return "summer"
	case "sep", "oct", "nov":
		return "autumn"
	default:
		return "invalid input: " + month
	}
}

// Instructions
// Create a Go function that takes a non-negative integer n. If n is positive, return the sum of all the digits from 0 to n, including n itself. If n is negative, return 0.
// For example, in case of 4, the sum would be 0 + 1 + 2 + 3 + 4 = 10.

func Accumulate(n int) int {
	sum := 0
	if n > 0 {
	for i := 0; i <= n; i++ {
		sum += i
		}
		return int(sum)
	}
	return 0
}

// Instructions
// Build a function that accepts two runes as input and returns a string containing all the runes that come between these two runes in the alphabet, in the correct order. For instance, if the input runes are 'f' and 'j', the function should return "ghi" regardless of the order in which the runes are given.

func BetweenLimits(from, to rune) string {
	var result string
	if from > to {
		from , to = to, from
	}
	for i := from+1; i < to; i++ {
		result += string(i)
	}
	return result
}

// // Instructions
// You're tasked with creating a function called Doop. This function takes three parameters:

// A value (integer).
// An operator, which can be one of the following: +, -, /, *, %.
// Another value (integer).
// In case of an invalid operator, invalid values, or incorrect number of arguments, the function returns 0. The program must also handle modulo and division by 0.
func Doop(a int, op string, b int) int {
	result := 0
	if op == "+" {
		result = a + b
	} else if op == "-" {
		result = a - b
	} else if op == "/" {
		if b == 0 {
			result = 0
		}
		result = a / b
	} else if op == "*" {
		result = a * b
	} else if op == "%" {
		result = a % b
	}
	return result
}


// Instructions
// Create a function that takes a positive integer as input and returns the corresponding number of letters from the Latin alphabet. The input integer won't be larger than the alphabet's length.

func AlphabetMastery(n int) string {
	var letter []rune // do NOT forget it's var XXX
	for i := 'a'; i < 'a'+rune(n);  i++ { // do NOT forget, you use rune 'a' to start it, until 'a' + the rune given "n", and you just add +1 each time
		letter = append(letter, i) // do NOT += here, as you append, it does it
	}
	return string(letter)
}

// Instructions
// Create a function that takes a step value n as input. Starting from z in the Latin alphabet, it should return the lowercase alphabet in reverse order as a string. For each letter, you skip n-1 letters. If n is 0 or negative, use a default step of 1.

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

// Instructions
// Create a Go function that finds all possible combinations of two two-digit numbers. The pairs should be in ascending order, and each number should be padded with a leading zero if it's less than 10. The pairs should be separated by a comma and a space. Each number within a pair should be separated by a space. The function should return a string containing these pairs.

func Pairs() string {
	var result string
	for num1 := 0; num1 <99; num1++ {
		for num2 := num1+1; num2 <99; num2++ {
			result = fmt.Sprintf("%d %d, ", num1, num2)
		}
	}
	result = result[:len(result)-2]
	return result
}

// Instructions
// Create a Go function that generates a series of unique triplets of digits. Each triplet should consist of different digits, and they should be in ascending order, from the smallest to the largest. The triplets should be separated by a comma and a space.
// For example, the function should return triplets like 012, 013, 014, 015.... Avoid combinations with all the same digits, like 000 or 999, and exclude triplets in descending order, like 987.

func Combinations() string {
	var result string
	for num1 := 0; num1 < 10; num1++ {
		for num2 := num1+1; num2 < 10; num2++ {
			for num3 := num2+1; num3 < 10; num3++ {
				result += fmt.Sprintf("&d&d&d, ", num1, num2, num3)
			}
		}
	}
	result = result[:len(result)-2]
	return result
}


// Instructions
// Create a function that takes a one-digit integer as input and returns a countdown string. The countdown should start from the given number, skip every second number, and end with 0!. For example, if the input is 7, the function should return "7, 5, 3, 1, 0!".

func Countdown(n int) string {
	var endStr string
	if n> 0 {
		for ; n>0; n -= 2 {
			nowRune := ('0' + n)
			endStr += string(nowRune) + " "
		}
	}
	endStr += "0!"
	return endStr
}



//Test by typing "go run exam.go" in bash

func main() {
	testFunction("Abacus", func() {
		fmt.Println("Abacus: ", Abacus(3, 7))
	})

	testFunction("Mean", func() {
		fmt.Println("Mean: ", Mean(8, 2, 4))
	})

	testFunction("Casting", func() {
		fmt.Println("Casting: ", Casting(8.5))
	})

	testFunction("ReverseAlphabetValue", func() {
		fmt.Println("ReverseAlphabetValue: ", ReverseAlphabetValue('g'))
	})

	testFunction("ShiftBy", func() {
		fmt.Println("ShiftBy: ", ShiftBy('g', 5))
	})

	testFunction("StrConcat", func() {
		fmt.Println("StrConcat: ", StrConcat("hello", "world", "|"))
	})

	testFunction("Accumulate", func() {
		fmt.Println("Accumulate: ", Accumulate(6))
	})

	testFunction("BetweenLimits", func() {
		fmt.Println("BetweenLimits: ", BetweenLimits('t', 'd'))
	})

	testFunction("Doop", func() {
		fmt.Println("Doop: ", Doop(3, "/", 4))
	})

	testFunction("IntVsFloat", func() {
		fmt.Println("IntVsFloat: ", IntVsFloat(3, 3.7))
	})

	testFunction("IsNegative", func() {
		fmt.Println("IsNegative: ", IsNegative(-5))
	})

	testFunction("Season", func() {
		fmt.Println("Season: ", Season("apr"))
	})

	testFunction("AlphabetMastery", func() {
		fmt.Println("AlphabetMastery: ", AlphabetMastery(8))
	})

	testFunction("Combinations", func() {
		fmt.Println("Combinations: ", Combinations())
	})

	testFunction("Countdown", func() {
		fmt.Println("Countdown: ", Countdown(9))
	})

	testFunction("Pairs", func() {
		fmt.Println("Pairs: ", Pairs())
	})

	testFunction("ReverseAlphabet", func() {
		fmt.Println("ReverseAlphabet: ", ReverseAlphabet(6))
	})
}

func testFunction(name string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s function is not implemented or caused an error: %v\n", name, r)
		}
	}()
	fn()
}
