package main

import (
	"fmt"
)

func StrConcatWith(strs []string, sep string) string {

}


func main() {
	toConcat := []string{"Hello!", " How", " are", " you?"}
	fmt.Println(StrConcatWith(toConcat, ":"))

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