package sprint

func Sqrt(n int) int {
	for a := 1; a*a <= n; a++ {
		if a*a == n {
			return a
		}
	}
	return 0
}