package main


func countdown(n int) string {
	if n < 0 || n > 9 {
		return ""
	}

	result := ""
	for i := n; i >= 0; i -= 2 {
		if i == 0 {
			result += intToString(i) + "!"
		} else {
			result += intToString(i) + ", "
		}
	}
	return result
}

func intToString(n int) string {
	switch n {
	case 0:
		return "0"
	case 1:
		return "1"
	case 2:
		return "2"
	case 3:
		return "3"
	case 4:
		return "4"
	case 5:
		return "5"
	case 6:
		return "6"
	case 7:
		return "7"
	case 8:
		return "8"
	case 9:
		return "9"
	default:
		return ""
	}
}

func main() {
	fmt.Println(Countdown(7))
		fmt.Println(Countdown(10))
			fmt.Println(Countdown(9))
}
