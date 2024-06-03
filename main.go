package main

import (
	"fmt"
)


func BalanceOut(arr []bool) []bool {
    var result []bool
    Ts := 0
    Fs := 0

    // Count the number of true and false values in the array
    for _, value := range arr {
        if value { // This is equivalent to if value == true
            Ts++
        } else {
            Fs++
        }
    }

    // Append the existing elements to the result
    result = append(result, arr...)

    // Calculate the difference and append the appropriate number of true or false values
    if Ts > Fs {
        toAdd := Ts - Fs
        for i := 0; i < toAdd; i++ {
            result = append(result, false)
        }
    } else {
        toAdd := Fs - Ts
        for i := 0; i < toAdd; i++ {
            result = append(result, true)
        }
    }

    return result
}

func main() {
	fmt.Println(BalanceOut([]bool{true, false, false, false}))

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