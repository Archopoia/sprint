package sprint


func Doop(a int, op string, b int) int {
	result := 0
	if op == "+" {
		result = a + b
	} else if op == "-" {
		result = a - b
	} else if op == "/" {
		if b == 0 {
			result = 0
		}
		result = a / b
	} else if op == "*" {
		result = a * b
	} else if op == "%" {
		result = a % b
	}
	return result
}
