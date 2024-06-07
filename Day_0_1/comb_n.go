package sprint

import (
	"fmt"
)


func CombN(n int) []string {
	return genComb(n, "", 0, []string{})
}

func genComb(n int, current string, start int, arr []string) []string {
	if len(current) == n {
		arr = append(arr, current)
		return arr
	}

	for i := start; i < 10; i++ {
		arr = genComb(n, current+fmt.Sprint(i), i+1, arr)
	}
	return arr
}