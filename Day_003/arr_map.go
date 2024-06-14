package sprint

func IsNegative(n int) bool {
	return n < 0
}

func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n <= 3 {
		return true
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}
	i := 5
	for i*i <= n {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
		i += 6
	}
	return true
}

// ArrMap applies the function f to each element of the slice a and returns a slice of the results. Similar as before.
func ArrMap(f func(int) bool, a []int) []bool {
	results := make([]bool, len(a))
	for i, v := range a {
		results[i] = f(v)
	}
	return results
}
