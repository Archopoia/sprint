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
		str = string('0'+(num%10)) + str
		num /= 10
				//How to convert an Int to a String without fmt ? Take the remainder of the number when divided by 10, converting it to a character, and appending it to the result string
	}
	return str
}


func main() {
	result := Countdown(7)
	fmt.Println(result)
}
