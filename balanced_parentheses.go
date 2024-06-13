package sprint

func BalancedParentheses(input string) bool {
	stack := []rune{}
	for _, char := range input {
		if char == '(' || char == '[' || char == '{' {
			stack = append(stack, char)
		} else if char == ')' && len(stack) > 0 && stack[len(stack)-1] == '(' {
			stack = stack[:len(stack)-1]
		} else if char == ']' && len(stack) > 0 && stack[len(stack)-1] == '[' {
			stack = stack[:len(stack)-1]
		} else if char == '}' && len(stack) > 0 && stack[len(stack)-1] == '{' {
			stack = stack[:len(stack)-1]
		} else {
			return false
		}
	}
	return len(stack) == 0
}
