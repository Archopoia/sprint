package sprint

import "math"

func Casting(n float64) int {
	// Round the float64 value to the nearest integer
	rounded := math.Round(n)
	// Convert the rounded float64 value to an int and returns it
	return int(rounded)
}
