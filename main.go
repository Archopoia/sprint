package main

import (
	"fmt"
)


func GenerateRange(min, max int) []int {
	var result []int
	if min >= max {
		return nil
	}
	for i := min; i<max; i++{
		result = append(result, i)
	}
	return result
}


func main() {
	fmt.Println(GenerateRange(15, 34))
	fmt.Println(GenerateRange(12, 6))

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