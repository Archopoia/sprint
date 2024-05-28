package sprint

func Abacus(a int, b int) int {
	return a / b
}

// Divide function that calls Abacus and prints the results
// fmt's function printf, prints the abacus & number I directly wrote, then in place of %d will be printed result1 which is the function's total.
// %d(ecimal) formats the next result into an integer in base 10, \n creates a newlines
// := declares & initialize a variable directly.
// func main() {
// 	result1 := sprint.Abacus(8, 3)
// 	fmt.Printf("Abacus(8, 3)\n>> %d\n", result1)

// 	result2 := sprint.Abacus(9, 2)
// 	fmt.Printf("Abacus(9, 2)\n>> %d\n", result2)
// }

// // Main function to execute Divide
// // func main() {
// // 	Abacus()
// // }
