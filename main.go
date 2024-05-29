package main

import (
	"fmt"
)

func IsLeapYear(year int) bool {
	if year % 4 == 0 {
		if year % 100 == 0 && year % 400 == 1{
			return false
		}
		return true
	} else {
	return false
}
}




func main() {
	// Call AlphabetMastery and print the result.
	fmt.Println("1:", IsLeapYear(2020)) //true
	fmt.Println("1:", IsLeapYear(2021))
	fmt.Println("1:", IsLeapYear(2022))
	fmt.Println("1:", IsLeapYear(2023))
	fmt.Println("1:", IsLeapYear(2024)) //true
	fmt.Println("1:", IsLeapYear(2100)) //false

}