package main

import (
	"fmt"
)

func AlphaNumber(n int) string {
	switch n {
	case 0:
		return "a"
	case 1:
		return "b"
	case 2:
		return "c"
	case 3:
		return "d"
	case 4:
		return "e"
	case 5:
		return "f"
	case 6:
		return "g"
	case 7:
		return "h"
	case 8:
		return "i"
	case 9:
		return "j"
	case -1:
		return "-b"
	case -2:
		return "-c"
	case -3:
		return "-d"
	case -4:
		return "-e"
	case -5:
		return "-f"
	case -6:
		return "-g"
	case -7:
		return "-h"
	case -8:
		return "-i"
	case -9:
		return "-j"
	default:
		return ""
	}
}

func main() {
	fmt.Println(AlphaNumber(7))
		fmt.Println(AlphaNumber(-3))
			fmt.Println(AlphaNumber(9))
}
