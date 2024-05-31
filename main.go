package main

import (
	"fmt"
)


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


func main() {
	fmt.Println(Countdown(15))
	fmt.Println(Countdown(9))

}

// rune to string:
// runeValue := 'A'
// stringValue := string(runeValue)

// string to rune:
// stringValue := "A"
// runeValue := []rune(stringValue)[0]

// int to rune:
// intValue := 65
// runeValue := rune(intValue)

// rune to int:
// runeValue := 'A'
// intValue := int(runeValue)