package main

import (
	"fmt"
)

func IsLeapYear(year int) bool {
	if year % 4 == 0 {
		if year % 100 == 0 {
			if year % 400 == 0 {
				return true
			}
			return false
		}
		return true
	}
	return false
}





func main() {
	// Call AlphabetMastery and print the result.
	fmt.Println("1:", IsLeapYear(2020)) //true
	fmt.Println("1:", IsLeapYear(2021)) //false
	fmt.Println("1:", IsLeapYear(2022)) //false
	fmt.Println("1:", IsLeapYear(2023)) //false
	fmt.Println("1:", IsLeapYear(2024)) //true
	fmt.Println("1:", IsLeapYear(2100)) //false
	fmt.Println("1:", IsLeapYear(1900)) //false
	fmt.Println("1:", IsLeapYear(2200)) //false

}