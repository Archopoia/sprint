package main

import (
	"fmt"
)

func Countdown(n int) string {
	result := ""
	for i := n; i >= 0; i-- {
		result += fmt.Sprintf("%d", i)
		if i != 0 {
			result += ", "
		} else {
			result += "!"
		}
	}
	return result
}


func main() {
	result := Countdown(7)
	fmt.Println(result)
}
