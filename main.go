package main

import (
	"fmt"
)

func Countdown(n int) string {
	result := ""
	for i := n; i >= 0; i-- {
		result += intToString(i) //add i to the function transforming Int to Strings
		if i != 0 {
			result += ", "
		} else {
			result += "!"
		}
	}
	return result
}

func intToString(num int) string {
	if num == 0 {
		return "0"
	}

	str := ""
	for num > 0 {
		digit := num % 10
		char := '0' + digit
		str = string(char) + str
		num /= 10
	}

	return str
}
				//How to convert an Int to a String without fmt ? Take the remainder of the number when divided by 10, converting it to a character, and appending it to the result string

func main() {
	fmt.Println(Countdown(7))
		fmt.Println(Countdown(10))
			fmt.Println(Countdown(9))
}
