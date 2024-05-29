package sprint

//if you want to test, change sprint to main. command is go run XXX

// import "fmt"

func Season(month string) string {
	switch month {
	case "jan", "feb", "dec":
		return "winter"
	case "mar", "apr", "may":
		return "spring"
	case "jun", "jul", "aug":
		return "summer"
	case "sep", "oct", "nov":
		return "autumn"
	default:
		return "invalid input: " + month
	}
}

// func main() {
// 	month := "hello, world"
// 	result := Season(month)
// 	fmt.Println(result)
// }
