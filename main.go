package main

import (
	"fmt"
)

func Combinations() string {
	result := ""
	first := true

	for i := 12; i <= 789; i++ {
		n1 := i / 100       // First digit
		n2 := (i / 10) % 10 // Second digit
		n3 := i % 10        // Third digit

		// Check if all digits are equal
		if n1 == n2 && n2 == n3 {
			continue
		}
		// Check if the digits form a descending sequence
		if n1 > n2 && n2 > n3 {
			continue
		}

		if !first {
			result += ", "
		}

		if i < 10 {
			result += "00" + string('0'+i)
		} else if i < 100 {
			result += "0" + string('0'+i/10) + string('0'+i%10)
		} else {
			result += string('0'+n1) + string('0'+n2) + string('0'+n3)
		}
		first = false

		fmt.Printf("%03d\n", i)
	}

	return result
}


func main() {
	result := Combinations()
	fmt.Println(result)
}
