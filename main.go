package main

import (
	"fmt"
)


func StrSplitBy(s, sep string) []string {
	var result []string
	for i, char := range s {
		if string(char) == sep {
            result = append(result, s[:i])
            s = s[i+1:]
        }
	}
	result = append(result, s)
	return result
}


func main() {
	s := "HelloHAhowHAareHAyou?"

	fmt.Println(StrSplitBy(s, "H"))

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