package abacus

import (
	"abacus"
	"fmt"
)

func Divider(a int, b int) int {
	return a / b
}

// := declares & initialize a variable directly
func Divide() {

	result1 := abacus.Divider(8, 3)              //file name . file's function name
	fmt.Printf("Abacus(8, 3)\n>> %d\n", result1) //fmt's function printf, prints the abacus & number I directly wrote, then in place of %d will be printed result1 which is the function's total.
	//%d(ecimal) formats the next result into an integer in base 10, \n creates a newline
	result2 := Abacus.Divider(9, 2)
	fmt.Printf("Abacus(9, 2)\n>> %d\n", result2)
}

// main function to execute Divide
func main() {
	Divide()
}
