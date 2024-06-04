package main

import (
	"fmt"
)

func IsLower(s string) bool {
 var result bool
	for _, r := range s { //translate the whole string into runes
	if r >= 98 && r <= 'z' {
		result =true
	} else {
		result =false
	}
}
return result
}


func main() {
	fmt.Println(IsLower("hello!"))
	fmt.Println(IsLower("hello"))
	fmt.Println(IsLower("wzvbTxoY9lE3g5iumRdNXz4}4H%PWR7W]4qCQsdAh)xa"))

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