package main

import (
	"fmt"
)

func StrLength(s string) []int {
runes := len([]rune(s)) //counting runes
bytes := len(s) //counting bytes
runesInt:= int(runes)
var result []int
result = append(result, runesInt, bytes)
return result
}


func main() {
	fmt.Println(StrLength("Hello World!"))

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