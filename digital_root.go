package sprint

func DigitalRoot(n int) int {
	num := n
	sum := n
	for num > 0 {
		digit := num % 10
		sum += digit
		num /= 10
	}
	return sum
}