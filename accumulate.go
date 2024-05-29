package sprint


// import "fmt"

// Accumulate function to sum numbers up to n and print each number
func Accumulate(n int) int {
	sum := 0
	if n > 0 {
		for i := 0; i <= n; i++ {
			fmt.Println(i)
			sum += i
		}
		return sum
	}
	return 0
}

// func main() {
// 	n := Accumulate(4)
// 	fmt.Println(n) // Output: 10
// }
