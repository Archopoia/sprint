package main

import (
	"fmt"
)

func IsLower(s string) bool {
 var result bool
	for _, r := range s { //translate the whole string into runes
		if r > 96 && r < 123 {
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
	fmt.Println(IsLower("gb1u3cn]rBD6IWIW(v"))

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