package mean_prog

// go run abacus_test.go

import (
	"T2" //file name
	"fmt"
)

func mean_prog() {

	result1 := T2.Abacus(1.15, -2.0, 8.35)
	fmt.Printf("Mean(1.15, -2.0, 8.35)\n>>  %.2f\n", result1) //%.2f = 2 decimal places for a floating point number, "." means that the following number will precise how many decimals
}
